# TorrentVPN Setup Guide

This guide will walk you through setting up TorrentVPN from scratch.

## Prerequisites

### Server Requirements
- Debian 11+ or Ubuntu 20.04+ server
- Root SSH access
- Minimum 1GB RAM
- 10GB disk space
- Public IP address

### Client Requirements
- Mac, Windows, or Linux desktop
- Node.js 18+ (for building client)
- Python 3.8+ (for server provisioning)

## Quick Start

### Option 1: Automated Provisioning (Recommended)

1. **Clone the repository:**
```bash
git clone https://github.com/tawseo/VPN-Very-unclosed.git
cd VPN-Very-unclosed
```

2. **Provision your server:**
```bash
cd provisioning
python3 provision_server.py --host <your-server-ip>
```

3. **Create a user on the server:**
```bash
ssh root@<your-server-ip> 'torrentvpn-server user create myusername'
```

4. **Export credentials:**
```bash
ssh root@<your-server-ip> 'torrentvpn-server user export myusername -o /tmp/myusername.ctru'
scp root@<your-server-ip>:/tmp/myusername.ctru .
```

5. **Start the server:**
```bash
ssh root@<your-server-ip> 'systemctl start torrentvpn'
```

6. **Build and run the client:**
```bash
cd ../client
npm install
npm start
```

7. **Import your CTRU file in the client and connect!**

### Option 2: Manual Setup

#### Server Setup

1. **Update system:**
```bash
apt-get update && apt-get upgrade -y
apt-get install -y build-essential git wget curl ufw iptables
```

2. **Install Go:**
```bash
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

3. **Clone and build:**
```bash
git clone https://github.com/tawseo/VPN-Very-unclosed.git /opt/torrentvpn
cd /opt/torrentvpn
go build -o /usr/local/bin/torrentvpn-server server/main.go
```

4. **Initialize server:**
```bash
torrentvpn-server init
```

5. **Create user:**
```bash
torrentvpn-server user create myusername
```

6. **Start server:**
```bash
torrentvpn-server start
```

#### Client Setup

1. **Install dependencies:**
```bash
cd client
npm install
```

2. **Build:**
```bash
npm run build
```

3. **Run:**
```bash
npm start
```

## Configuration

### Server Configuration

The server configuration is located at `/etc/torrentvpn/config.yaml`:

```yaml
version: "0.1.0"
server:
  data_dir: /var/lib/torrentvpn
  log_level: info
  pid_file: /var/run/torrentvpn.pid
network:
  port: 8443
  tunnel_interface: tun0
  ip_range: 10.8.0.0/24
  dns:
    - 1.1.1.1
    - 8.8.8.8
security:
  cert_dir: /etc/torrentvpn/certs
  ca_file: /etc/torrentvpn/certs/ca.crt
  cert_file: /etc/torrentvpn/certs/server.crt
  key_file: /etc/torrentvpn/certs/server.key
  users_db: /var/lib/torrentvpn/users.db
  password_auth: false
  require_cert: true
torrent:
  dht_port: 6881
  bootstrap_nodes:
    - router.bittorrent.com:6881
    - dht.transmissionbt.com:6881
  peer_id_prefix: TVPN
  max_connections: 50
```

### Firewall Configuration

Required ports:
- **8443/TCP**: VPN connections
- **6881/UDP**: DHT for peer discovery
- **22/TCP**: SSH (for management)

```bash
ufw allow 8443/tcp
ufw allow 6881/udp
ufw allow ssh
ufw enable
```

## User Management

### Create User
```bash
torrentvpn-server user create <username>
```

### List Users
```bash
torrentvpn-server user list
```

### Export Credentials (CTRU File)
```bash
torrentvpn-server user export <username> -o <username>.ctru
```

### Delete User
```bash
torrentvpn-server user delete <username>
```

## CTRU File Format

CTRU (Credential Torrent Remote User) files contain:
- Username and user ID
- Server connection details
- CA certificate
- User certificate
- User private key

**Security:** CTRU files are encrypted with AES-256-GCM using a key derived from your password via Argon2id.

**Keep your CTRU file secure!** It contains everything needed to connect to your VPN.

## Troubleshooting

### Server won't start
```bash
# Check logs
journalctl -u torrentvpn -f

# Verify configuration
torrentvpn-server status
```

### Connection fails
1. Verify server is running: `systemctl status torrentvpn`
2. Check firewall: `ufw status`
3. Verify certificates: `ls -la /etc/torrentvpn/certs/`
4. Check server logs: `journalctl -u torrentvpn`

### Cannot import CTRU file
- Verify you're using the correct password
- Check file is not corrupted
- Ensure file has `.ctru` extension

## Security Best Practices

1. **Use strong passwords** for CTRU file encryption
2. **Keep CTRU files secure** - they grant full VPN access
3. **Regularly update** the server system packages
4. **Monitor logs** for suspicious activity
5. **Rotate certificates** periodically
6. **Use full disk encryption** on the server
7. **Disable password authentication** for SSH

## Advanced Topics

### Custom DNS Servers

Edit `/etc/torrentvpn/config.yaml`:
```yaml
network:
  dns:
    - 1.1.1.1
    - 8.8.8.8
```

### IP Range Configuration

Change the VPN subnet:
```yaml
network:
  ip_range: 10.8.0.0/24
```

### Multiple Servers

You can run multiple TorrentVPN servers:
1. Provision multiple servers
2. Export CTRU files from each
3. Import different CTRU files in the client
4. Switch between servers in the client UI

## Support

For issues and questions:
- GitHub Issues: https://github.com/tawseo/VPN-Very-unclosed/issues
- Documentation: https://github.com/tawseo/VPN-Very-unclosed/docs
