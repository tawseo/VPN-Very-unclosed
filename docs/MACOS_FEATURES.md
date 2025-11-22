# TorrentVPN for macOS - Features

Native macOS client with full system integration.

## Interface

### macOS Big Sur/Monterey/Ventura/Sonoma Design

- **SF Pro Display** font for native macOS look
- **Vibrancy effects** for modern glassmorphism
- **Custom scrollbars** matching macOS style
- **Smooth animations** using macOS animation curves
- **Retina support** for crisp graphics on all displays
- **Dark Mode** automatic adaptation

### Screenshots

**Main Window** - Clean, native macOS design
**Status Panel** - Real-time connection monitoring
**Settings** - Simple CTRU import interface

## Native Features

### 1. Menu Bar Integration

Full macOS menu bar with standard shortcuts:

**Application Menu** (TorrentVPN):
- About TorrentVPN
- Preferences... (`⌘,`)
- Services
- Hide/Show controls
- Quit TorrentVPN (`⌘Q`)

**File Menu**:
- Import CTRU File... (`⌘O`)
- Close (`⌘W`)

**Connection Menu**:
- Connect (`⌘K`)
- Disconnect (`⌘D`)
- Server Status

**Edit Menu**:
- Standard editing commands
- Full keyboard navigation

**View Menu**:
- Zoom controls
- Fullscreen toggle (`^⌘F`)
- Developer tools

**Window Menu**:
- Minimize (`⌘M`)
- Zoom
- Bring All to Front (macOS only)

**Help Menu**:
- Documentation
- Report Issue
- About TorrentVPN

### 2. System Tray Icon

**Menu Bar Icon Features**:
- Always visible in menu bar
- Shows connection status
- Quick actions menu
- Click to show/hide main window

**Tray Menu**:
- Show TorrentVPN
- Connect/Disconnect
- Quit

### 3. Native Notifications

**System Notifications** for:
- ✅ VPN Connected
- ❌ VPN Disconnected
- 📥 CTRU Imported Successfully
- ⚠️ Connection Errors
- 🔧 Server Provisioning Updates

Notifications appear in Notification Center with proper icons and actions.

### 4. Window Management

**Native Window Controls**:
- Draggable titlebar area
- Traffic lights (close, minimize, zoom)
- Hidden inset titlebar for modern look
- Vibrancy sidebar effect
- Minimize to tray on close
- Restore from Dock/Tray

**Behaviors**:
- `⌘W` closes window (minimizes to tray)
- `⌘Q` quits application
- Clicking Dock icon shows window
- Clicking tray icon shows window

### 5. Keyboard Shortcuts

All standard macOS shortcuts:

| Shortcut | Action |
|----------|--------|
| `⌘K` | Connect to VPN |
| `⌘D` | Disconnect from VPN |
| `⌘O` | Open/Import CTRU File |
| `⌘W` | Close Window |
| `⌘M` | Minimize |
| `⌘Q` | Quit |
| `⌘,` | Preferences |
| `⌘H` | Hide TorrentVPN |
| `⌥⌘H` | Hide Others |
| `⌘C` | Copy |
| `⌘V` | Paste |
| `⌘A` | Select All |
| `⌘Z` | Undo |
| `⇧⌘Z` | Redo |
| `⌘0` | Actual Size |
| `⌘+` | Zoom In |
| `⌘-` | Zoom Out |
| `^⌘F` | Toggle Fullscreen |
| `⌥⌘I` | Developer Tools |

### 6. File Handling

**CTRU File Association**:
- Double-click `.ctru` files to open in TorrentVPN
- Drag & drop support
- macOS file dialogs with `.ctru` filter
- Quick Look support (coming soon)

### 7. Architecture Support

**Universal Binary**:
- Native Apple Silicon (M1/M2/M3) support
- Intel (x64) support
- Automatic architecture selection
- Optimized performance for each platform

### 8. Security & Permissions

**Hardened Runtime**:
- Code signing with entitlements
- Gatekeeper compatibility
- Notarization ready

**Network Permissions**:
- Automatic firewall configuration prompt
- TLS certificate validation
- Secure keychain integration (coming soon)

## Advanced Features

### Developer Tools

Access via `⌥⌘I`:
- JavaScript console
- Network inspector
- Performance profiler
- Element inspector

### Preferences

Access via `⌘,` or Menu → Preferences:
- Connection settings (coming soon)
- Appearance options (coming soon)
- Notification preferences (coming soon)

## Comparison: macOS vs Other Platforms

| Feature | macOS | Windows | Linux |
|---------|-------|---------|-------|
| Native UI | ✅ SF Pro | ⚠️ Generic | ⚠️ Generic |
| Menu Bar | ✅ Full | ❌ | ❌ |
| System Tray | ✅ | ✅ | ✅ |
| Notifications | ✅ Native | ✅ Native | ⚠️ Varies |
| Keyboard Shortcuts | ✅ Mac-style | ✅ Win-style | ✅ Linux-style |
| Window Vibrancy | ✅ | ❌ | ❌ |
| Auto Dark Mode | ✅ | ✅ | ⚠️ Varies |
| Universal Binary | ✅ (ARM+x64) | ✅ (x64) | ✅ (Multi) |
| DMG Installer | ✅ | ❌ (NSIS) | ❌ (deb/rpm) |
| Retina Support | ✅ | ⚠️ HiDPI | ⚠️ Varies |

## Performance

### Optimizations

- **Native rendering** using system APIs
- **Hardware acceleration** for graphics
- **Memory efficient** (~150MB RAM typical)
- **Battery friendly** minimal CPU usage when idle
- **Fast launch** < 2 seconds cold start

### Resource Usage

**Idle**:
- RAM: ~100-150MB
- CPU: < 1%
- Disk: ~150MB

**Active VPN Connection**:
- RAM: ~150-200MB
- CPU: 2-5% (depending on traffic)
- Network: Minimal overhead (~5%)

## Future Enhancements

- [ ] Touch Bar support (MacBook Pro)
- [ ] Keychain integration for passwords
- [ ] Quick Look preview for CTRU files
- [ ] Spotlight search integration
- [ ] Share Sheet integration
- [ ] Focus Mode integration (macOS 12+)
- [ ] Lock Screen widget (macOS 14+)
- [ ] Stage Manager support (macOS 13+)

## Compatibility

**Minimum Requirements**:
- macOS 10.13 (High Sierra) or later
- 4GB RAM
- 500MB disk space

**Tested On**:
- ✅ macOS 14 Sonoma
- ✅ macOS 13 Ventura
- ✅ macOS 12 Monterey
- ✅ macOS 11 Big Sur
- ✅ macOS 10.15 Catalina
- ⚠️ macOS 10.13-10.14 (Limited testing)

**Architecture**:
- ✅ Apple Silicon (M1/M2/M3)
- ✅ Intel (x64)

## Support

For macOS-specific issues:
- [Installation Guide](MAC_INSTALL.md)
- [General Issues](https://github.com/tawseo/VPN-Very-unclosed/issues)
- [Discussions](https://github.com/tawseo/VPN-Very-unclosed/discussions)
