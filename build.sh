#!/bin/bash
# Build script for Matrix Hospitable Bridge
# This excludes crypto/libolm which requires C dependencies

echo "Building Matrix Hospitable Bridge..."

# Build without encryption support (no libolm dependency)
CGO_ENABLED=1 go build -tags "nocrypto" -ldflags "-s -w" -o mautrix-hospitable .

if [ $? -eq 0 ]; then
    echo "✅ Build successful! Binary: mautrix-hospitable"
    ls -la mautrix-hospitable
else
    echo "❌ Build failed"
    exit 1
fi