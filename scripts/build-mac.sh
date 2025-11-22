#!/bin/bash
#
# macOS Build Script for TorrentVPN
# Builds a universal binary (Intel + Apple Silicon) DMG installer
#

set -e  # Exit on error

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "  TorrentVPN macOS Build Script"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Change to client directory
cd "$(dirname "$0")/../client"

# Step 1: Check prerequisites
echo -e "${BLUE}[1/6]${NC} Checking prerequisites..."

if ! command -v node &> /dev/null; then
    echo -e "${YELLOW}⚠${NC}  Node.js not found. Install with: brew install node"
    exit 1
fi

if ! command -v npm &> /dev/null; then
    echo -e "${YELLOW}⚠${NC}  npm not found. Install Node.js first."
    exit 1
fi

if ! command -v rsvg-convert &> /dev/null; then
    echo -e "${YELLOW}⚠${NC}  rsvg-convert not found. Installing..."
    brew install librsvg
fi

echo -e "${GREEN}✓${NC} Prerequisites OK"
echo ""

# Step 2: Install dependencies
echo -e "${BLUE}[2/6]${NC} Installing dependencies..."
npm install
echo -e "${GREEN}✓${NC} Dependencies installed"
echo ""

# Step 3: Generate icons
echo -e "${BLUE}[3/6]${NC} Generating app icons..."

cd assets

if [ ! -f "icon.icns" ]; then
    echo "  Creating iconset..."
    mkdir -p icon.iconset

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

    iconutil -c icns icon.iconset -o icon.icns
    rm -rf icon.iconset
    echo -e "${GREEN}✓${NC} App icon created"
else
    echo -e "${GREEN}✓${NC} App icon already exists"
fi

if [ ! -f "tray-icon.png" ]; then
    echo "  Creating tray icons..."
    rsvg-convert -w 32 -h 32 icon-template.svg > tray-icon.png
    rsvg-convert -w 64 -h 64 icon-template.svg > tray-icon@2x.png
    echo -e "${GREEN}✓${NC} Tray icons created"
else
    echo -e "${GREEN}✓${NC} Tray icons already exist"
fi

cd ..
echo ""

# Step 4: Build TypeScript
echo -e "${BLUE}[4/6]${NC} Building TypeScript..."
npm run build
echo -e "${GREEN}✓${NC} TypeScript compiled"
echo ""

# Step 5: Package application
echo -e "${BLUE}[5/6]${NC} Packaging application for macOS..."
echo "  Building universal binary (Intel + Apple Silicon)..."
npm run package:mac
echo -e "${GREEN}✓${NC} Application packaged"
echo ""

# Step 6: Show results
echo -e "${BLUE}[6/6]${NC} Build complete!"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${GREEN}✓ Build successful!${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "Output files:"
ls -lh build/*.dmg 2>/dev/null || echo "  No DMG files found"
ls -lh build/*.zip 2>/dev/null || echo "  No ZIP files found"
echo ""
echo "Installation:"
echo "  1. Open build/TorrentVPN-*.dmg"
echo "  2. Drag TorrentVPN to Applications"
echo "  3. Launch from Applications or Spotlight"
echo ""
echo "Distribute:"
echo "  Share the DMG file with users"
echo ""
