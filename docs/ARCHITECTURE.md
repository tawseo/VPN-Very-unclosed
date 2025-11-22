# TorrentVPN Architecture

## Overview

TorrentVPN is a decentralized VPN alternative built on torrent protocol technology with military-grade encryption.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                        Client Layer                          │
├─────────────────────────────────────────────────────────────┤
│  Electron App (Mac/Windows/Linux)                           │
│  ├── UI (HTML/CSS/JS)                                       │
│  ├── VPN Client (TypeScript)                                │
│  ├── CTRU Manager                                           │
│  └── Crypto Module (AES-256-GCM)                            │
└────────────────────┬────────────────────────────────────────┘
                     │
                     │ TLS 1.3 + Certificate Auth
                     │ Custom Torrent Protocol
                     │
┌────────────────────▼────────────────────────────────────────┐
│                      Protocol Layer                          │
├─────────────────────────────────────────────────────────────┤
│  Torrent-Based VPN Protocol                                 │
│  ├── DHT for Peer Discovery                                 │
│  ├── uTP for Transport                                      │
│  ├── AES-256-GCM Encryption                                 │
│  └── TLS 1.3 Wrapper                                        │
└────────────────────┬────────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────────┐
│                       Server Layer                           │
├─────────────────────────────────────────────────────────────┤
│  Go VPN Server                                              │
│  ├── Connection Manager                                     │
│  ├── Tunnel Manager                                         │
│  ├── Authentication (Certificate-based)                     │
│  ├── User Management                                        │
│  └── Traffic Router                                         │
└─────────────────────────────────────────────────────────────┘
                     │
                     ▼
              Internet Traffic
```

## Components

### 1. Client Application

**Technology:** TypeScript + Electron

**Responsibilities:**
- User interface
- CTRU file management (import/export)
- VPN connection management
- Traffic routing from local machine
- Status monitoring

**Key Files:**
- `client/src/main.ts` - Main process
- `client/src/vpn/client.ts` - VPN client logic
- `client/src/ctru/manager.ts` - CTRU file handling
- `client/src/crypto/crypto.ts` - Client-side encryption

### 2. Custom Protocol

**Technology:** Go + anacrolix/torrent

**Features:**
- Uses BitTorrent DHT for peer discovery
- uTP (Micro Transport Protocol) for connections
- TLS 1.3 for transport security
- Double encryption: TLS + AES-256-GCM session encryption

**Why Torrent Protocol?**
- Decentralized peer discovery
- NAT traversal capabilities
- Robust in restrictive networks
- High performance transport (uTP)

### 3. Server

**Technology:** Go

**Responsibilities:**
- Accept and manage client connections
- Certificate-based authentication
- Create and manage tunnels
- Route traffic to internet
- User and session management

**Key Modules:**
- `server/vpn/server.go` - Core VPN server
- `server/protocol/torrentvpn.go` - Protocol implementation
- `server/auth/` - Authentication and user management
- `server/crypto/` - Cryptographic operations

### 4. Provisioning

**Technology:** Python + Bash

**Responsibilities:**
- Automated server setup
- Security hardening
- Certificate generation
- System configuration

## Security Architecture

### Encryption Layers

1. **Transport Layer (TLS 1.3)**
   - Certificate-based authentication
   - Perfect forward secrecy
   - Only TLS 1.3 ciphers allowed

2. **Session Layer (AES-256-GCM)**
   - Unique session key per connection
   - Authenticated encryption
   - Additional layer beyond TLS

3. **File Encryption (CTRU)**
   - Password-based encryption
   - Argon2id key derivation
   - AES-256-GCM for data

### Certificate Hierarchy

```
CA Certificate (10 years)
├── Server Certificate (5 years)
└── Client Certificates (2 years each)
    ├── User 1
    ├── User 2
    └── User N
```

### Authentication Flow

```
1. Client presents certificate
2. Server verifies against CA
3. Server checks username in certificate
4. Server verifies user exists and is active
5. Session encryption keys exchanged
6. Connection established
```

## Data Flow

### Outbound Traffic (Client → Internet)

```
1. Application sends data to VPN tunnel interface
2. Client encrypts with session key (AES-256-GCM)
3. Encrypted data sent over TLS to server
4. Server decrypts session encryption
5. Server routes packet to internet via NAT
6. Response follows reverse path
```

### Connection Establishment

```
1. Client imports CTRU file (decrypts with password)
2. Client extracts certificates and server info
3. Client initiates TLS connection to server
4. Mutual TLS authentication (client + server certs)
5. Session keys negotiated
6. Tunnel created
7. Routes configured on client
```

## CTRU File Format

```json
{
  "version": "1.0",
  "username": "alice",
  "user_id": "a1b2c3d4...",
  "server": {
    "host": "vpn.example.com",
    "port": 8443
  },
  "certificates": {
    "ca": "-----BEGIN CERTIFICATE-----\n...",
    "cert": "-----BEGIN CERTIFICATE-----\n...",
    "key": "-----BEGIN RSA PRIVATE KEY-----\n..."
  },
  "created_at": "2025-01-15T10:30:00Z"
}
```

**Encrypted with:** `Argon2id(password) + AES-256-GCM`

## Network Architecture

### Server Network Configuration

```
Internet
   │
   ├── Port 8443/TCP ──► VPN Connections (TLS)
   ├── Port 6881/UDP ──► DHT Peer Discovery
   └── Port 22/TCP ───► SSH Management
   │
   ▼
┌──────────────────┐
│  TorrentVPN      │
│  Server          │
│  ┌────────────┐  │
│  │  tun0      │  │ ◄── Virtual tunnel interface
│  │ 10.8.0.1   │  │
│  └────────────┘  │
│        │         │
│  ┌────▼──────┐  │
│  │ NAT/Route │  │
│  └────┬──────┘  │
│       │         │
│  ┌────▼──────┐  │
│  │   eth0    │  │ ◄── Physical interface
│  └───────────┘  │
└──────────────────┘
```

### Client Network Configuration

```
Applications
   │
   ▼
┌──────────────────┐
│  Routing Table   │
│  ┌────────────┐  │
│  │Default via │  │
│  │   tun0     │  │ ◄── Route all traffic through VPN
│  └────────────┘  │
└────────┬─────────┘
         │
┌────────▼─────────┐
│   tun0           │ ◄── Virtual tunnel interface
│   10.8.0.2       │
└────────┬─────────┘
         │
┌────────▼─────────┐
│  VPN Client      │
│  ┌────────────┐  │
│  │ Encrypt    │  │
│  │ AES-256    │  │
│  └────────────┘  │
└────────┬─────────┘
         │
┌────────▼─────────┐
│   TLS 1.3        │
│   Connection     │
└────────┬─────────┘
         │
         ▼
    Physical NIC
```

## Performance Considerations

### Optimizations

1. **Zero-copy networking** where possible
2. **Connection pooling** for efficiency
3. **Concurrent packet processing** using Go routines
4. **Efficient encryption** with AES-NI hardware acceleration
5. **UDP transport (uTP)** for lower latency

### Scalability

- Single server: ~50 concurrent clients
- Horizontal scaling: Deploy multiple servers
- Load balancing: Use multiple CTRU files

## Security Features

- ✅ Military-grade encryption (AES-256-GCM)
- ✅ Certificate-based authentication
- ✅ No password authentication
- ✅ Perfect forward secrecy
- ✅ Encrypted credential storage (CTRU)
- ✅ Full disk encryption support
- ✅ SSH hardening
- ✅ Firewall configuration
- ✅ Zero-knowledge architecture
- ✅ Certificate pinning

## Future Enhancements

1. Multi-hop routing
2. Split tunneling
3. Kill switch
4. DNS leak protection
5. IPv6 support
6. Auto-reconnect
7. Bandwidth management
8. Traffic obfuscation
9. Mobile clients (iOS/Android)
10. Web-based management panel
