# App Assets

## Icon Files

To generate proper macOS icons, you need to create an `.icns` file from the SVG template.

### Generate .icns file (macOS):

1. **Install iconutil** (comes with Xcode Command Line Tools):
```bash
xcode-select --install
```

2. **Convert SVG to PNG at multiple sizes**:
```bash
# Install rsvg-convert if needed
brew install librsvg

# Create iconset directory
mkdir -p icon.iconset

# Generate required sizes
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

# Clean up
rm -rf icon.iconset
```

### Quick Alternative (using online tool):

1. Go to https://cloudconvert.com/svg-to-icns
2. Upload `icon-template.svg`
3. Convert and download as `icon.icns`
4. Place in this directory

## Tray Icon

For the tray icon, create a simple 16x16 PNG:
```bash
rsvg-convert -w 32 -h 32 icon-template.svg > tray-icon.png
rsvg-convert -w 64 -h 64 icon-template.svg > tray-icon@2x.png
```

## Files Needed

- `icon.icns` - Main application icon
- `tray-icon.png` - Menu bar icon (16x16 @1x)
- `tray-icon@2x.png` - Menu bar icon (32x32 @2x)
- `entitlements.mac.plist` - macOS app entitlements
