.PHONY: all build-server build-client install clean test

all: build-server build-client

# Server build
build-server:
	@echo "Building TorrentVPN server..."
	cd server && go build -o ../bin/torrentvpn-server main.go
	@echo "Server built: bin/torrentvpn-server"

# Client build
build-client:
	@echo "Building TorrentVPN client..."
	cd client && npm install && npm run build
	@echo "Client built: client/dist/"

# Install server (requires root)
install-server:
	@echo "Installing TorrentVPN server..."
	cp bin/torrentvpn-server /usr/local/bin/
	chmod +x /usr/local/bin/torrentvpn-server
	@echo "Server installed to /usr/local/bin/torrentvpn-server"

# Package client
package-client-mac:
	cd client && npm run package:mac

package-client-win:
	cd client && npm run package:win

package-client-linux:
	cd client && npm run package:linux

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf client/dist/
	rm -rf client/build/
	rm -rf client/node_modules/

# Run tests
test:
	cd server && go test ./...
	cd client && npm test

# Development
dev-server:
	cd server && go run main.go start

dev-client:
	cd client && npm run dev

# Initialize server
init-server:
	torrentvpn-server init

# Create systemd service
install-service:
	@echo "Creating systemd service..."
	cp scripts/torrentvpn.service /etc/systemd/system/
	systemctl daemon-reload
	systemctl enable torrentvpn
	@echo "Service installed and enabled"

# Help
help:
	@echo "TorrentVPN Build System"
	@echo ""
	@echo "Available targets:"
	@echo "  make build-server         - Build the VPN server"
	@echo "  make build-client         - Build the client application"
	@echo "  make install-server       - Install server binary (requires root)"
	@echo "  make package-client-mac   - Package client for macOS"
	@echo "  make package-client-win   - Package client for Windows"
	@echo "  make package-client-linux - Package client for Linux"
	@echo "  make clean                - Remove build artifacts"
	@echo "  make test                 - Run tests"
	@echo "  make dev-server           - Run server in development mode"
	@echo "  make dev-client           - Run client in development mode"
	@echo "  make help                 - Show this help message"
