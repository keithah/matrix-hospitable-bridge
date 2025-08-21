#!/bin/bash
# Script to upload Hospitable logo to Matrix homeserver

if [ -z "$1" ]; then
    echo "Usage: $0 <homeserver_url> [access_token]"
    echo "Example: $0 https://matrix.beeper.com"
    exit 1
fi

HOMESERVER="$1"
TOKEN="$2"

# If no token provided, try to get from environment
if [ -z "$TOKEN" ]; then
    TOKEN="$MATRIX_ACCESS_TOKEN"
fi

if [ -z "$TOKEN" ]; then
    echo "Error: No access token provided. Set MATRIX_ACCESS_TOKEN or pass as second argument"
    exit 1
fi

# Convert SVG to PNG if ImageMagick is available
if command -v convert &> /dev/null; then
    echo "Converting SVG to PNG..."
    convert -background none -resize 256x256 assets/hospitable-logo.svg assets/hospitable-logo.png
    LOGO_FILE="assets/hospitable-logo.png"
    CONTENT_TYPE="image/png"
else
    LOGO_FILE="assets/hospitable-logo.svg"
    CONTENT_TYPE="image/svg+xml"
fi

# Upload to Matrix
echo "Uploading logo to $HOMESERVER..."
RESPONSE=$(curl -s -X POST \
    -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: $CONTENT_TYPE" \
    --data-binary "@$LOGO_FILE" \
    "$HOMESERVER/_matrix/media/r0/upload")

# Extract MXC URL
MXC_URL=$(echo "$RESPONSE" | grep -o '"content_uri":"[^"]*"' | cut -d'"' -f4)

if [ -n "$MXC_URL" ]; then
    echo "✅ Logo uploaded successfully!"
    echo "MXC URL: $MXC_URL"
    echo ""
    echo "Update this in pkg/connector/connector.go:"
    echo "NetworkIcon: \"$MXC_URL\","
else
    echo "❌ Failed to upload logo"
    echo "Response: $RESPONSE"
fi