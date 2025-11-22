package protocol

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"github.com/anacrolix/dht/v2"
	"github.com/anacrolix/torrent"
	"github.com/tawseo/VPN-Very-unclosed/server/config"
	"github.com/tawseo/VPN-Very-unclosed/server/crypto"
)

var (
	ErrConnectionClosed = errors.New("connection closed")
)

// TorrentVPN implements VPN over custom torrent-based protocol
type TorrentVPN struct {
	config      *config.Config
	client      *torrent.Client
	dhtServer   *dht.Server
	listener    net.Listener
	tlsConfig   *tls.Config
	connections map[string]*Connection
	mu          sync.RWMutex
	acceptChan  chan *Connection
	closeChan   chan struct{}
}

// Connection represents a VPN client connection
type Connection struct {
	Username   string
	RemoteIP   net.IP
	conn       net.Conn
	encKey     []byte
	closed     bool
	mu         sync.Mutex
}

func NewTorrentVPN(cfg *config.Config) (*TorrentVPN, error) {
	// Load TLS certificates
	tlsConfig, err := loadTLSConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to load TLS config: %w", err)
	}

	tvpn := &TorrentVPN{
		config:      cfg,
		tlsConfig:   tlsConfig,
		connections: make(map[string]*Connection),
		acceptChan:  make(chan *Connection, 10),
		closeChan:   make(chan struct{}),
	}

	return tvpn, nil
}

func (t *TorrentVPN) Start() error {
	// Initialize DHT for peer discovery
	dhtConfig := dht.ServerConfig{
		StartingNodes: func() ([]dht.Addr, error) {
			var addrs []dht.Addr
			for _, node := range t.config.Torrent.BootstrapNodes {
				addr, err := dht.NewAddr(node)
				if err != nil {
					log.Printf("Warning: invalid bootstrap node %s: %v", node, err)
					continue
				}
				addrs = append(addrs, addr)
			}
			return addrs, nil
		},
	}

	var err error
	t.dhtServer, err = dht.NewServer(&dhtConfig)
	if err != nil {
		return fmt.Errorf("failed to create DHT server: %w", err)
	}

	// Initialize torrent client for the protocol
	torrentConfig := torrent.NewDefaultClientConfig()
	torrentConfig.ListenPort = t.config.Torrent.DHTPort
	torrentConfig.DhtStartingNodes = func() ([]dht.Addr, error) {
		return dhtConfig.StartingNodes()
	}

	t.client, err = torrent.NewClient(torrentConfig)
	if err != nil {
		return fmt.Errorf("failed to create torrent client: %w", err)
	}

	// Start TLS listener
	addr := fmt.Sprintf(":%d", t.config.Network.Port)
	listener, err := tls.Listen("tcp", addr, t.tlsConfig)
	if err != nil {
		return fmt.Errorf("failed to start listener: %w", err)
	}
	t.listener = listener

	// Start accepting connections
	go t.acceptLoop()

	log.Printf("TorrentVPN protocol started on %s", addr)
	log.Printf("DHT listening on port %d", t.config.Torrent.DHTPort)

	return nil
}

func (t *TorrentVPN) Stop() {
	close(t.closeChan)

	if t.listener != nil {
		t.listener.Close()
	}

	if t.client != nil {
		t.client.Close()
	}

	if t.dhtServer != nil {
		t.dhtServer.Close()
	}

	// Close all connections
	t.mu.Lock()
	for _, conn := range t.connections {
		conn.Close()
	}
	t.mu.Unlock()
}

func (t *TorrentVPN) Accept() (*Connection, error) {
	select {
	case conn := <-t.acceptChan:
		return conn, nil
	case <-t.closeChan:
		return nil, ErrConnectionClosed
	}
}

func (t *TorrentVPN) acceptLoop() {
	for {
		conn, err := t.listener.Accept()
		if err != nil {
			select {
			case <-t.closeChan:
				return
			default:
				log.Printf("Accept error: %v", err)
				continue
			}
		}

		go t.handleNewConnection(conn)
	}
}

func (t *TorrentVPN) handleNewConnection(rawConn net.Conn) {
	// Perform TLS handshake (already done by tls.Listener)
	tlsConn, ok := rawConn.(*tls.Conn)
	if !ok {
		rawConn.Close()
		return
	}

	// Get client certificate for authentication
	state := tlsConn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		log.Println("Client did not provide certificate")
		rawConn.Close()
		return
	}

	cert := state.PeerCertificates[0]
	username := cert.Subject.CommonName

	// Generate session encryption key
	encKey, err := crypto.GenerateRandomBytes(32)
	if err != nil {
		log.Printf("Failed to generate encryption key: %v", err)
		rawConn.Close()
		return
	}

	// Create connection object
	conn := &Connection{
		Username: username,
		RemoteIP: net.ParseIP(rawConn.RemoteAddr().String()),
		conn:     rawConn,
		encKey:   encKey,
	}

	// Register connection
	t.mu.Lock()
	connID := fmt.Sprintf("%s-%d", username, time.Now().UnixNano())
	t.connections[connID] = conn
	t.mu.Unlock()

	// Send to accept channel
	select {
	case t.acceptChan <- conn:
	case <-t.closeChan:
		conn.Close()
		return
	}
}

func (c *Connection) Read(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return 0, ErrConnectionClosed
	}

	// Read encrypted data
	n, err := c.conn.Read(b)
	if err != nil {
		return 0, err
	}

	// Decrypt data using session key
	decrypted, err := crypto.DecryptAESGCM(b[:n], c.encKey)
	if err != nil {
		return 0, fmt.Errorf("decryption failed: %w", err)
	}

	copy(b, decrypted)
	return len(decrypted), nil
}

func (c *Connection) Write(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return 0, ErrConnectionClosed
	}

	// Encrypt data using session key
	encrypted, err := crypto.EncryptAESGCM(b, c.encKey)
	if err != nil {
		return 0, fmt.Errorf("encryption failed: %w", err)
	}

	// Write encrypted data
	n, err := c.conn.Write(encrypted)
	if err != nil {
		return 0, err
	}

	return n, nil
}

func (c *Connection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true
	return c.conn.Close()
}

func (c *Connection) RemoteAddr() string {
	return c.conn.RemoteAddr().String()
}

func loadTLSConfig(cfg *config.Config) (*tls.Config, error) {
	// Load server certificate and key
	cert, err := tls.LoadX509KeyPair(cfg.Security.CertFile, cfg.Security.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load server certificate: %w", err)
	}

	// Load CA certificate for client verification
	caCert, err := crypto.LoadCertificate(cfg.Security.CAFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load CA certificate: %w", err)
	}

	caPool := x509.NewCertPool()
	caPool.AddCert(caCert)

	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    caPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_CHACHA20_POLY1305_SHA256,
		},
	}, nil
}
