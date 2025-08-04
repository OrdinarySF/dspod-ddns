#!/bin/bash

# DDNS Universal Build Script
# 一键构建所有平台版本

set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
YELLOW='\033[0;33m'
NC='\033[0m' # No Color

# Build version
VERSION=${1:-"latest"}
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')
COMMIT_SHA=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Create build directory
mkdir -p build

echo -e "${BLUE}============================================${NC}"
echo -e "${BLUE}DDNS Cross-Platform Build${NC}"
echo -e "${BLUE}============================================${NC}"
echo -e "Version: ${VERSION}"
echo -e "Build Time: ${BUILD_TIME}"
echo -e "Commit: ${COMMIT_SHA}\n"

# Build configurations
declare -A platforms=(
    ["linux/amd64"]="dnspod-ddns-linux-amd64"
    ["linux/arm64"]="dnspod-ddns-linux-arm64"
    ["linux/386"]="dnspod-ddns-linux-386"
    ["linux/arm"]="dnspod-ddns-linux-armv7l"  # 32-bit ARM (ARMv7)
    ["linux/mips"]="dnspod-ddns-linux-mips"
    ["linux/mipsle"]="dnspod-ddns-linux-mipsle"
    ["darwin/amd64"]="dnspod-ddns-darwin-amd64"
    ["darwin/arm64"]="dnspod-ddns-darwin-arm64"
    ["windows/amd64"]="dnspod-ddns-windows-amd64.exe"
    ["windows/386"]="dnspod-ddns-windows-386.exe"
    ["windows/arm64"]="dnspod-ddns-windows-arm64.exe"
)

# LDFLAGS for smaller binaries
LDFLAGS="-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.CommitSHA=${COMMIT_SHA}"

# Build success count
SUCCESS_COUNT=0
TOTAL_COUNT=0

# Build for each platform
for platform in "${!platforms[@]}"; do
    output="build/${platforms[$platform]}"
    IFS='/' read -r -a platform_split <<< "$platform"
    GOOS="${platform_split[0]}"
    GOARCH="${platform_split[1]}"
    
    TOTAL_COUNT=$((TOTAL_COUNT + 1))
    echo -e "${BLUE}Building for ${GOOS}/${GOARCH}...${NC}"
    
    # Build with optimizations
    if env GOOS=$GOOS GOARCH=$GOARCH CGO_ENABLED=0 go build \
        -ldflags "$LDFLAGS" \
        -trimpath \
        -o "$output" \
        . 2>/dev/null; then
        
        echo -e "${GREEN}✓ Built: $output${NC}"
        # Show file size
        if [ -f "$output" ]; then
            size=$(ls -lh "$output" | awk '{print $5}')
            echo -e "  Size: $size"
            SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
        fi
    else
        echo -e "${RED}✗ Failed to build for ${GOOS}/${GOARCH}${NC}"
    fi
    echo
done

# Build UPX compressed versions for standard Linux
echo -e "${BLUE}============================================${NC}"
echo -e "${BLUE}Building UPX compressed versions...${NC}"
echo -e "${BLUE}============================================${NC}"

mkdir -p build/upx

if command -v upx >/dev/null 2>&1; then
    echo -e "${GREEN}✓ UPX found, creating compressed versions${NC}"
    
    # UPX architectures (excluding Darwin)
    declare -A upx_targets=(
        ["linux/amd64"]="dnspod-ddns-linux-amd64"
        ["linux/arm64"]="dnspod-ddns-linux-arm64"
        ["linux/386"]="dnspod-ddns-linux-386"
        ["linux/arm"]="dnspod-ddns-linux-armv7l"
    )
    
    for platform in "${!upx_targets[@]}"; do
        source_file="build/${upx_targets[$platform]}"
        target_file="build/upx/${upx_targets[$platform]}-upx"
        
        if [ -f "$source_file" ]; then
            echo -e "${BLUE}Compressing ${upx_targets[$platform]}...${NC}"
            cp "$source_file" "$target_file"
            
            if upx --best --lzma "$target_file" >/dev/null 2>&1; then
                original_size=$(ls -lh "$source_file" | awk '{print $5}')
                compressed_size=$(ls -lh "$target_file" | awk '{print $5}')
                echo -e "  ${GREEN}✓ Compressed: $original_size → $compressed_size${NC}"
            else
                rm -f "$target_file"
                echo -e "  ${YELLOW}⚠ UPX compression failed${NC}"
            fi
        fi
    done
    
    echo -e "${YELLOW}Note: UPX versions may not work on all systems (especially OpenWrt)${NC}"
else
    echo -e "${YELLOW}⚠ UPX not found, skipping compressed versions${NC}"
    echo -e "  Install UPX: sudo apt-get install upx"
fi

echo

echo

# Generate checksums
echo -e "${BLUE}Generating checksums...${NC}"
cd build
sha256sum dnspod-ddns-* > checksums.sha256
cd ..

# Summary
echo -e "\n${BLUE}============================================${NC}"
echo -e "${GREEN}Build Complete!${NC}"
echo -e "${BLUE}============================================${NC}"
echo -e "Successfully built: ${SUCCESS_COUNT}/${TOTAL_COUNT} targets"
echo -e "All binaries are in the 'build' directory"

# Show directory structure
echo -e "\n${BLUE}Build output:${NC}"
tree build 2>/dev/null || ls -la build/

echo -e "\n${BLUE}Deployment Options:${NC}"

echo -e "\n${GREEN}1. Standard Linux (UPX compressed):${NC}"
if [ -d "build/upx" ] && [ "$(ls -A build/upx 2>/dev/null)" ]; then
    echo -e "  ${YELLOW}scp build/upx/dnspod-ddns-linux-amd64-upx server:/usr/bin/dnspod-ddns${NC}"
    echo -e "  ${YELLOW}chmod +x /usr/bin/dnspod-ddns${NC}"
    echo -e "  - File size: ~1.5-1.7MB"
    echo -e "  - ${RED}Warning: May not work on all systems${NC}"
else
    echo -e "  ${YELLOW}UPX versions not available (install UPX and rebuild)${NC}"
fi

echo -e "\n${GREEN}2. Standard versions:${NC}"
echo -e "  ${YELLOW}scp build/dnspod-ddns-linux-* server:/usr/bin/dnspod-ddns${NC}"
echo -e "  - File size: ~5.3-6.8MB"
echo -e "  - Most compatible option"

echo -e "\n${BLUE}Architecture Guide:${NC}"
echo -e "  - ARMv7l (32-bit): dnspod-ddns-linux-armv7l (Raspberry Pi 2/3, older routers)"
echo -e "  - ARM64: dnspod-ddns-linux-arm64 (Raspberry Pi 4, newer routers)"
echo -e "  - x86_64: dnspod-ddns-linux-amd64 (PC, servers)"
echo -e "  - MIPS: dnspod-ddns-linux-mips/mipsle (many routers)"

echo -e "\n${BLUE}To verify checksums:${NC}"
echo -e "  cd build && sha256sum -c checksums.sha256"