# TorrentVPN for macOS - Installation Guide

Complete guide for building and installing TorrentVPN on macOS.

## System Requirements

- **macOS**: 10.13 (High Sierra) or later
- **Architecture**: Intel (x64) or Apple Silicon (ARM64)
- **RAM**: 4GB minimum
- **Disk Space**: 500MB for application

## Quick Install (DMG)

### Option 1: Download Pre-built DMG (Recommended)

1. Download `TorrentVPN-0.1.0.dmg` from releases
2. Open the DMG file
3. Drag **TorrentVPN.app** to **Applications** folder
4. Launch from Applications or Spotlight

### Option 2: Build from Source

## Prerequisites

Install development tools:

```bash
# Install Homebrew (if not installed)
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install Node.js and npm
brew install node

# Install librsvg (for icon generation)
brew install librsvg

# Optional: Install Xcode Command Line Tools
xcode-select --install
```

## Build Instructions

### 1. Clone Repository

```bash
git clone https://github.com/tawseo/VPN-Very-unclosed.git
cd VPN-Very-unclosed/client
```

### 2. Install Dependencies

```bash
npm install
```

### 3. Generate App Icons

```bash
cd assets

# Create iconset directory
mkdir -p icon.iconset

# Generate all required sizes
rsvg-convert -w 16 -h 16 icon-template.svg > icon.iconset/icon_16x16.png
rsvg-convert -w 32 -h 32 icon-template.svg > icon.iconset/icon_16x16@2x.png
rsvg-convert -w 32 -h 32 icon-template.svg > icon.iconset/icon_32x32.png
rsvg-convert -w 64 -h 64 icon-template.svg > icon.iconset/icon_32x32@2x.png
rsvg-convert -w 128 -h 128 icon-template.svg > icon.iconset/icon_128x128.png
rsvg-convert -w 256 -h 256 icon-template.svg > icon.iconset/icon_128x128@2x.png
rsvg-convert -w 256 -h 256 icon-template.svg > icon.iconset/icon_256x256.png
rsvg-convert -w 512 -h 512 icon-template.svg > icon.iconset/icon_256x256@2x.png
rsvg-convert -w 512 -h 512 icon-template.svg > icon.iconset/icon_512x512.png
rsvg-convert -w 1024 -h 1024 icon-template.svg > icon.iconset/icon_512x512@2x.png

# Convert to .icns
iconutil -c icns icon.iconset -o icon.icns

# Generate tray icons
rsvg-convert -w 32 -h 32 icon-template.svg > tray-icon.png
rsvg-convert -w 64 -h 64 icon-template.svg > tray-icon@2x.png

# Clean up
rm -rf icon.iconset

cd ..
```

### 4. Build Application

```bash
# Build TypeScript
npm run build

# Test the app
npm start
```

### 5. Package for Distribution

#### Build DMG Installer (Both Intel & Apple Silicon)

```bash
npm run package:mac
```

This creates:
- `build/TorrentVPN-0.1.0.dmg` - Universal DMG installer
- `build/TorrentVPN-0.1.0-mac.zip` - ZIP archive

#### Build for Specific Architecture

```bash
# Intel only
npm run package:mac -- --x64

# Apple Silicon only
npm run package:mac -- --arm64
```

## Installation

### From DMG

1. **Open the DMG**:
   ```bash
   open build/TorrentVPN-0.1.0.dmg
   ```

2. **Drag to Applications**:
   - Drag **TorrentVPN** icon to **Applications** folder

3. **First Launch**:
   - Open **Applications** folder
   - Right-click **TorrentVPN.app**
   - Select **Open**
   - Click **Open** in the security dialog

### From ZIP

1. **Extract**:
   ```bash
   unzip build/TorrentVPN-0.1.0-mac.zip
   ```

2. **Move to Applications**:
   ```bash
   mv TorrentVPN.app /Applications/
   ```

3. **Launch**:
   ```bash
   open /Applications/TorrentVPN.app
   ```

## First Run

### Bypass Gatekeeper (if needed)

If macOS blocks the app:

1. Open **System Preferences** → **Security & Privacy**
2. Click **Open Anyway** next to the TorrentVPN message
3. Or use Terminal:
   ```bash
   xattr -cr /Applications/TorrentVPN.app
   ```

## Features

### macOS-Specific Features

- ✅ **Native Menu Bar**: Full macOS menu integration
- ✅ **System Tray Icon**: Quick access from menu bar
- ✅ **Native Notifications**: System notification support
- ✅ **Keyboard Shortcuts**:
  - `⌘ K` - Connect
  - `⌘ D` - Disconnect
  - `⌘ O` - Import CTRU file
  - `⌘ ,` - Preferences
  - `⌘ Q` - Quit
- ✅ **Dark Mode Support**: Automatic dark mode adaptation
- ✅ **Retina Display**: High-resolution graphics
- ✅ **Window Management**: Minimize to tray, drag titlebar
- ✅ **Vibrancy Effects**: macOS blur and transparency

### Usage

1. **Import CTRU File**:
   - Menu: **File** → **Import CTRU File...**
   - Or: **⌘ O**
   - Select your `.ctru` file
   - Enter password

2. **Connect to VPN**:
   - Click **Connect** button
   - Or: **⌘ K**
   - Or: Menu bar icon → **Connect**

3. **Monitor Connection**:
   - Status shown in main window
   - Menu bar tooltip shows connection status
   - Notifications for connection events

## Troubleshooting

### App Won't Open

**"TorrentVPN.app is damaged"**

```bash
xattr -cr /Applications/TorrentVPN.app
sudo spctl --master-disable  # Disable Gatekeeper temporarily
open /Applications/TorrentVPN.app
sudo spctl --master-enable   # Re-enable Gatekeeper
```

### Build Fails

**Missing dependencies:**
```bash
rm -rf node_modules
npm install
```

**Icon generation fails:**
```bash
brew install librsvg
```

**Electron builder errors:**
```bash
npm install electron-builder --save-dev
npm run build
```

### Permission Issues

**Network permissions:**

TorrentVPN needs network access. Grant in:
**System Preferences** → **Security & Privacy** → **Firewall** → **Firewall Options**

### Menu Bar Icon Not Showing

The menu bar icon requires a proper icon file. Ensure:
```bash
ls client/assets/tray-icon.png
```

If missing, generate:
```bash
cd client/assets
rsvg-convert -w 32 -h 32 icon-template.svg > tray-icon.png
```

## Uninstallation

### Complete Removal

```bash
# Remove application
rm -rf /Applications/TorrentVPN.app

# Remove application data
rm -rf ~/Library/Application\ Support/TorrentVPN
rm -rf ~/Library/Preferences/com.torrentvpn.client.plist
rm -rf ~/Library/Logs/TorrentVPN

# Remove caches
rm -rf ~/Library/Caches/com.torrentvpn.client
```

## Code Signing (Optional)

For distribution, sign the app with your Apple Developer certificate:

```bash
export APPLE_ID="your-apple-id@email.com"
export APPLE_ID_PASSWORD="app-specific-password"
export TEAM_ID="your-team-id"

npm run package:mac
```

Add to `package.json`:
```json
{
  "build": {
    "mac": {
      "identity": "Developer ID Application: Your Name (TEAM_ID)"
    }
  }
}
```

## Keyboard Shortcuts Reference

| Shortcut | Action |
|----------|--------|
| `⌘ K` | Connect to VPN |
| `⌘ D` | Disconnect from VPN |
| `⌘ O` | Import CTRU File |
| `⌘ W` | Close Window |
| `⌘ M` | Minimize Window |
| `⌘ Q` | Quit TorrentVPN |
| `⌘ ,` | Preferences |
| `⌘ H` | Hide TorrentVPN |
| `⌥⌘ H` | Hide Others |
| `⌘ 0` | Actual Size |
| `⌘ +` | Zoom In |
| `⌘ -` | Zoom Out |
| `^⌘ F` | Toggle Fullscreen |

## Support

- **Documentation**: https://github.com/tawseo/VPN-Very-unclosed/docs
- **Issues**: https://github.com/tawseo/VPN-Very-unclosed/issues
- **Discussions**: https://github.com/tawseo/VPN-Very-unclosed/discussions

## Advanced

### Development Mode

```bash
cd client
npm run dev     # Watch mode - auto rebuild on changes
npm start       # Run in development
```

### Custom Build Configuration

Edit `client/package.json` → `build` section for customization:

```json
{
  "build": {
    "dmg": {
      "backgroundColor": "#667eea",
      "window": {
        "width": 540,
        "height": 380
      }
    }
  }
}
```

### Debug Logs

Enable debug output:
```bash
export DEBUG=electron*
npm start
```

View logs:
```bash
tail -f ~/Library/Logs/TorrentVPN/main.log
```
