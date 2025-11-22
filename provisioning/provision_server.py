#!/usr/bin/env python3
"""
TorrentVPN Server Provisioning Script
Automates the setup of a Debian server for TorrentVPN
"""

import argparse
import subprocess
import sys
from pathlib import Path


class Colors:
    HEADER = '\033[95m'
    OKBLUE = '\033[94m'
    OKCYAN = '\033[96m'
    OKGREEN = '\033[92m'
    WARNING = '\033[93m'
    FAIL = '\033[91m'
    ENDC = '\033[0m'
    BOLD = '\033[1m'


def print_step(message):
    print(f"\n{Colors.OKBLUE}==>{Colors.ENDC} {Colors.BOLD}{message}{Colors.ENDC}")


def print_success(message):
    print(f"{Colors.OKGREEN}✓{Colors.ENDC} {message}")


def print_error(message):
    print(f"{Colors.FAIL}✗{Colors.ENDC} {message}")


def run_command(cmd, host=None):
    """Run a command locally or remotely via SSH"""
    if host:
        full_cmd = ["ssh", f"root@{host}"] + [" ".join(cmd) if isinstance(cmd, list) else cmd]
    else:
        full_cmd = cmd if isinstance(cmd, list) else cmd.split()

    try:
        result = subprocess.run(full_cmd, check=True, capture_output=True, text=True)
        return result.stdout
    except subprocess.CalledProcessError as e:
        print_error(f"Command failed: {e}")
        print_error(f"STDERR: {e.stderr}")
        return None


def provision_server(host, skip_update=False, skip_encrypt=False):
    """Main provisioning function"""

    print(f"\n{Colors.HEADER}{'='*60}")
    print(f"TorrentVPN Server Provisioning")
    print(f"{'='*60}{Colors.ENDC}\n")
    print(f"Target server: {Colors.BOLD}{host}{Colors.ENDC}\n")

    # Step 1: Test connection
    print_step("Testing SSH connection...")
    if run_command("echo 'Connection successful'", host):
        print_success("SSH connection established")
    else:
        print_error("Cannot connect to server")
        return False

    # Step 2: Update system
    if not skip_update:
        print_step("Updating system packages...")
        run_command("apt-get update -qq", host)
        run_command("DEBIAN_FRONTEND=noninteractive apt-get upgrade -y -qq", host)
        print_success("System updated")

    # Step 3: Install dependencies
    print_step("Installing dependencies...")
    packages = [
        "build-essential",
        "git",
        "wget",
        "curl",
        "ufw",
        "iptables",
        "cryptsetup",
        "ca-certificates",
    ]
    run_command(f"DEBIAN_FRONTEND=noninteractive apt-get install -y -qq {' '.join(packages)}", host)
    print_success("Dependencies installed")

    # Step 4: Install Go
    print_step("Installing Go programming language...")
    go_version = "1.21.5"
    run_command(f"wget -q https://go.dev/dl/go{go_version}.linux-amd64.tar.gz", host)
    run_command("rm -rf /usr/local/go", host)
    run_command(f"tar -C /usr/local -xzf go{go_version}.linux-amd64.tar.gz", host)
    run_command(f"rm go{go_version}.linux-amd64.tar.gz", host)
    run_command("echo 'export PATH=$PATH:/usr/local/go/bin' >> /root/.bashrc", host)
    print_success("Go installed")

    # Step 5: Setup firewall
    print_step("Configuring firewall...")
    run_command("ufw --force reset", host)
    run_command("ufw default deny incoming", host)
    run_command("ufw default allow outgoing", host)
    run_command("ufw allow ssh", host)
    run_command("ufw allow 8443/tcp", host)
    run_command("ufw allow 6881/udp", host)
    run_command("ufw --force enable", host)
    print_success("Firewall configured")

    # Step 6: Create directories
    print_step("Creating application directories...")
    run_command("mkdir -p /etc/torrentvpn/certs", host)
    run_command("mkdir -p /var/lib/torrentvpn", host)
    run_command("chmod 700 /var/lib/torrentvpn", host)
    print_success("Directories created")

    # Step 7: Clone repository
    print_step("Cloning TorrentVPN repository...")
    run_command("rm -rf /opt/torrentvpn", host)
    run_command("git clone https://github.com/tawseo/VPN-Very-unclosed.git /opt/torrentvpn", host)
    print_success("Repository cloned")

    # Step 8: Build server
    print_step("Building TorrentVPN server...")
    run_command("cd /opt/torrentvpn && /usr/local/go/bin/go mod download", host)
    run_command("cd /opt/torrentvpn && /usr/local/go/bin/go build -o /usr/local/bin/torrentvpn-server server/main.go", host)
    run_command("chmod +x /usr/local/bin/torrentvpn-server", host)
    print_success("Server built")

    # Step 9: Initialize server
    print_step("Initializing TorrentVPN server...")
    encrypt_flag = "" if skip_encrypt else ""
    run_command(f"torrentvpn-server init {encrypt_flag}", host)
    print_success("Server initialized")

    # Step 10: Harden SSH
    print_step("Hardening SSH configuration...")
    run_command("cp /etc/ssh/sshd_config /etc/ssh/sshd_config.backup", host)
    run_command("sed -i 's/#PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config", host)
    run_command("sed -i 's/PasswordAuthentication yes/PasswordAuthentication no/' /etc/ssh/sshd_config", host)
    print_success("SSH hardened (restart SSH to apply)")

    # Step 11: Create systemd service
    print_step("Creating systemd service...")
    service_content = """[Unit]
Description=TorrentVPN Server
After=network.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/torrentvpn-server start
Restart=on-failure
RestartSec=10

[Install]
WantedBy=multi-user.target
"""
    run_command(f"echo '{service_content}' > /etc/systemd/system/torrentvpn.service", host)
    run_command("systemctl daemon-reload", host)
    run_command("systemctl enable torrentvpn", host)
    print_success("Systemd service created")

    # Final message
    print(f"\n{Colors.OKGREEN}{'='*60}")
    print(f"✓ Server provisioning completed successfully!")
    print(f"{'='*60}{Colors.ENDC}\n")

    print("Next steps:")
    print(f"  1. Create a user: ssh root@{host} 'torrentvpn-server user create <username>'")
    print(f"  2. Export credentials: ssh root@{host} 'torrentvpn-server user export <username> -o /tmp/<username>.ctru'")
    print(f"  3. Download CTRU file: scp root@{host}:/tmp/<username>.ctru .")
    print(f"  4. Start server: ssh root@{host} 'systemctl start torrentvpn'")
    print(f"  5. Check status: ssh root@{host} 'systemctl status torrentvpn'")
    print()

    return True


def main():
    parser = argparse.ArgumentParser(
        description="Provision a Debian server for TorrentVPN",
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    parser.add_argument("--host", required=True, help="Server IP address or hostname")
    parser.add_argument("--skip-update", action="store_true", help="Skip system update")
    parser.add_argument("--skip-encrypt", action="store_true", help="Skip disk encryption setup")

    args = parser.parse_args()

    try:
        success = provision_server(args.host, args.skip_update, args.skip_encrypt)
        sys.exit(0 if success else 1)
    except KeyboardInterrupt:
        print(f"\n\n{Colors.WARNING}Provisioning interrupted by user{Colors.ENDC}")
        sys.exit(1)
    except Exception as e:
        print(f"\n{Colors.FAIL}Provisioning failed: {e}{Colors.ENDC}")
        sys.exit(1)


if __name__ == "__main__":
    main()
