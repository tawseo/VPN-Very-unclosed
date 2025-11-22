package vpn

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/tawseo/VPN-Very-unclosed/server/config"
	"github.com/tawseo/VPN-Very-unclosed/server/protocol"
)

type Server struct {
	config    *config.Config
	protocol  *protocol.TorrentVPN
	tunnels   map[string]*Tunnel
	mu        sync.RWMutex
	startTime time.Time
	stats     *Statistics
}

type Tunnel struct {
	ID       string
	Username string
	ClientIP net.IP
	BytesRX  uint64
	BytesTX  uint64
	Created  time.Time
}

type Statistics struct {
	TotalBytesRX uint64
	TotalBytesTX uint64
	ActiveTunnels int
	TotalConnections uint64
}

func NewServer(cfg *config.Config) (*Server, error) {
	// Initialize torrent-based VPN protocol
	proto, err := protocol.NewTorrentVPN(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize protocol: %w", err)
	}

	return &Server{
		config:    cfg,
		protocol:  proto,
		tunnels:   make(map[string]*Tunnel),
		stats:     &Statistics{},
		startTime: time.Now(),
	}, nil
}

func (s *Server) Start() error {
	log.Printf("Starting TorrentVPN server on port %d", s.config.Network.Port)

	// Start the torrent-based VPN protocol
	if err := s.protocol.Start(); err != nil {
		return fmt.Errorf("failed to start protocol: %w", err)
	}

	// Set up connection handler
	go s.handleConnections()

	log.Println("Server started successfully")
	return nil
}

func (s *Server) Stop() {
	log.Println("Stopping server...")

	// Close all tunnels
	s.mu.Lock()
	for id := range s.tunnels {
		delete(s.tunnels, id)
	}
	s.mu.Unlock()

	// Stop protocol
	s.protocol.Stop()

	log.Println("Server stopped")
}

func (s *Server) handleConnections() {
	for {
		// Accept incoming connections through torrent protocol
		conn, err := s.protocol.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		// Handle connection in goroutine
		go s.handleClient(conn)
	}
}

func (s *Server) handleClient(conn *protocol.Connection) {
	log.Printf("New connection from %s (user: %s)", conn.RemoteAddr(), conn.Username)

	// Create tunnel
	tunnel := &Tunnel{
		ID:       generateTunnelID(),
		Username: conn.Username,
		ClientIP: conn.RemoteIP,
		Created:  time.Now(),
	}

	s.mu.Lock()
	s.tunnels[tunnel.ID] = tunnel
	s.stats.TotalConnections++
	s.stats.ActiveTunnels++
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.tunnels, tunnel.ID)
		s.stats.ActiveTunnels--
		s.mu.Unlock()
		conn.Close()
		log.Printf("Connection closed for %s", conn.Username)
	}()

	// Handle traffic routing
	s.routeTraffic(conn, tunnel)
}

func (s *Server) routeTraffic(conn *protocol.Connection, tunnel *Tunnel) {
	buffer := make([]byte, 65535)

	for {
		// Read from client
		n, err := conn.Read(buffer)
		if err != nil {
			if err != protocol.ErrConnectionClosed {
				log.Printf("Error reading from client: %v", err)
			}
			break
		}

		// Update statistics
		tunnel.BytesRX += uint64(n)
		s.mu.Lock()
		s.stats.TotalBytesRX += uint64(n)
		s.mu.Unlock()

		// Route packet to internet
		// (Simplified - actual implementation would handle IP routing)
		packet := buffer[:n]
		if err := s.routePacket(packet); err != nil {
			log.Printf("Error routing packet: %v", err)
			continue
		}

		// Send response back to client
		// (Simplified - actual implementation would handle responses)
	}
}

func (s *Server) routePacket(packet []byte) error {
	// Simplified packet routing
	// Actual implementation would:
	// 1. Parse IP packet
	// 2. Apply NAT
	// 3. Route to internet
	// 4. Handle responses
	return nil
}

func generateTunnelID() string {
	return fmt.Sprintf("tunnel-%d", time.Now().UnixNano())
}

type ServerStatus struct {
	State                 string
	Uptime                string
	ConnectedClients      int
	TotalBytesTransferred uint64
	ActiveTunnels         int
	Clients               []ClientStatus
}

type ClientStatus struct {
	Username          string
	IPAddress         string
	BytesTransferred  uint64
}

func GetStatus(cfg *config.Config) (*ServerStatus, error) {
	// This would query the actual running server
	// For now, return a placeholder
	return &ServerStatus{
		State:                 "Running",
		Uptime:                "0h 0m",
		ConnectedClients:      0,
		TotalBytesTransferred: 0,
		ActiveTunnels:         0,
		Clients:               []ClientStatus{},
	}, nil
}
