# Matrix Hospitable Bridge

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A Matrix bridge for [Hospitable](https://hospitable.com) property management system. This bridge connects your Hospitable guest conversations directly to Matrix rooms, enabling seamless communication management.

## 🚀 Features

- **🏠 Property Management**: Automatic room creation for each guest reservation
- **💬 Real-time Messaging**: Bidirectional message sync between Hospitable and Matrix
- **📱 Guest Communications**: Individual rooms for each guest conversation
- **🖼️ Attachment Support**: Images and files from Hospitable sync to Matrix
- **🔄 Webhook Support**: Real-time event processing via Hospitable webhooks
- **🔐 Secure Authentication**: Uses Hospitable Personal Access Tokens (PAT)
- **⚡ Auto-sync**: Polls for new messages and conversations every 30 seconds
- **🛡️ Double Puppeting**: Host messages appear as sent by the actual Matrix user
- **🧹 Management Commands**: Manual sync, refresh, and cleanup commands

## 📦 Installation

### Prerequisites

- Go 1.21+
- Matrix homeserver with bridge support
- Hospitable account with API access

### Building from Source

```bash
git clone https://github.com/keithah/matrix-hospitable-bridge.git
cd matrix-hospitable-bridge
go mod download
go build -o mautrix-hospitable
```

## 🔑 Setup

### 1. Get Hospitable PAT Token

1. Log in to [my.hospitable.com](https://my.hospitable.com)
2. Go to **Apps** → **API access** → **Access tokens**
3. Click **+ Add new** and select **Read** and **Write** permissions
4. Copy your Personal Access Token

### 2. Configure the Bridge

Create a configuration file (see `config.example.yaml`):

```yaml
# Hospitable API configuration
hospitable_api_url: https://api.hospitable.com/v2
admin_user: "@yourusername:yourserver.com"

# Matrix homeserver configuration
homeserver:
    address: https://matrix.yourserver.com
    domain: yourserver.com

# Bridge configuration
appservice:
    address: http://localhost:29338
    hostname: 0.0.0.0
    port: 29338
    
    id: hospitable
    bot_username: hospitablebot
    bot_displayname: Hospitable Bridge
    bot_avatar: "mxc://yourserver.com/hospitable-logo"
    
    as_token: "your_as_token_here"
    hs_token: "your_hs_token_here"

# Database
database:
    type: sqlite3
    uri: mautrix-hospitable.db

# Logging
logging:
    min_level: info
    writers:
    - type: stdout
      format: pretty-colored
```

### 3. Register the Bridge

```bash
# Generate registration file
./mautrix-hospitable -g

# Copy registration to homeserver and restart it
sudo cp registration.yaml /etc/matrix-synapse/
# Add to homeserver.yaml app_service_config_files
```

### 4. Start the Bridge

```bash
./mautrix-hospitable -c config.yaml
```

## 🎯 Usage

### Initial Setup

1. Start a chat with `@hospitablebot:yourserver.com`
2. Send `login` and provide your Hospitable PAT token
3. The bridge will automatically sync your reservations and create Matrix rooms

### Room Management

- **Room Names**: `(Property Name) - Guest Name - Jan 1-6`
- **Auto-creation**: Rooms are created automatically for active reservations
- **Date Format**: Shows arrival and departure dates (e.g., "Jan 1-6" or "Jan 31-Feb 2")
- **Message Sync**: All guest messages appear in real-time
- **Bidirectional**: Send messages from Matrix back to guests

### Commands

- `help` - Show available commands
- `sync` - Force sync all reservations and messages
- `refresh` - Clear cache and refresh conversations
- `logout` - Disconnect from Hospitable

### Webhook Integration (Optional)

Set up webhooks in Hospitable for real-time event processing:

1. Go to Hospitable webhook settings
2. Add webhook URL: `https://yourbridge.com/_matrix/mau/hospitable/webhook`
3. Select events: reservations, messages, properties, reviews
4. Configure webhook secret in bridge config

## 🏗️ Architecture

### Project Structure

```
├── main.go                    # Application entry point
├── pkg/
│   ├── connector/             # Matrix bridge connector
│   │   └── connector.go       # Main bridge logic
│   └── webhook/               # Webhook handling
│       └── handler.go         # Webhook event processor
├── config.example.yaml        # Example configuration
├── docker-compose.yml         # Docker deployment
└── deployment/                # Deployment scripts
```

### Data Flow

1. **Polling**: Bridge polls Hospitable API every 30 seconds for new messages
2. **Room Creation**: Automatically creates Matrix rooms for new reservations
3. **Message Sync**: Bidirectional message synchronization
4. **Webhooks**: Real-time event processing (optional)
5. **Echo Prevention**: Prevents message loops between platforms

## 🔧 Configuration

### Environment Variables

- `HOSPITABLE_PAT` - Your Hospitable Personal Access Token
- `MATRIX_CONFIG_PATH` - Path to bridge configuration file

### Advanced Options

```yaml
# Polling interval (default: 30s)
sync_interval: 30s

# Maximum reservations to sync (default: 10)
max_reservations: 10

# Webhook configuration
webhook:
    secret: "your_webhook_secret"
    verify_signature: true

# Message limits
message_limit: 50
backfill_limit: 100
```

## 🐳 Docker Deployment

```bash
# Using Docker Compose
docker-compose up -d

# Or manually
docker build -t matrix-hospitable-bridge .
docker run -d \
    -v ./config.yaml:/config.yaml \
    -p 29338:29338 \
    matrix-hospitable-bridge
```

## 🔍 Troubleshooting

### Common Issues

1. **Authentication Failed**
   - Verify your PAT token has Read and Write permissions
   - Check token expiration in Hospitable settings

2. **No Messages Syncing**
   - Ensure reservations have recent activity
   - Check bridge logs for API errors
   - Try `refresh` command to clear cache

3. **Rooms Not Created**
   - Verify Matrix homeserver registration
   - Check appservice tokens are correct
   - Ensure bot has room creation permissions

### Debug Mode

```bash
# Run with debug logging
./mautrix-hospitable -c config.yaml -l debug

# Check specific API calls
export HOSPITABLE_DEBUG=1
./mautrix-hospitable -c config.yaml
```

### Logs

```bash
# Bridge logs
tail -f /var/log/mautrix-hospitable/bridge.log

# Matrix homeserver logs
journalctl -u matrix-synapse -f
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes and add tests
4. Run the test suite (`go test ./...`)
5. Commit your changes (`git commit -m 'Add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

## 📋 API Coverage

| Hospitable API | Status | Usage |
|----------------|--------|-------|
| Properties | ✅ | Room organization |
| Reservations | ✅ | Room creation trigger |
| Messages | ✅ | Bidirectional sync |
| Reviews | ✅ | Future integration |
| User | ✅ | Authentication |
| Webhooks | ✅ | Real-time events |

## 🔗 Related Projects

- [hospitable-go](https://github.com/keithah/hospitable-go) - Go SDK for Hospitable API
- [matrix-hostex-bridge](https://github.com/keithah/matrix-hostex-bridge) - Similar bridge for Hostex
- [mautrix-go](https://github.com/mautrix/go) - Matrix bridge framework

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built with [mautrix-go](https://github.com/mautrix/go) bridge framework
- Uses [hospitable-go](https://github.com/keithah/hospitable-go) SDK
- Inspired by the Matrix bridging ecosystem
- Thanks to the Hospitable team for their API

## 📞 Support

- **Issues**: [GitHub Issues](https://github.com/keithah/matrix-hospitable-bridge/issues)
- **Matrix Room**: `#hospitable-bridge:beeper.com`
- **Documentation**: [Bridge Documentation](./docs/)
- **API Reference**: [Hospitable API Docs](https://developer.hospitable.com/docs/public-api-docs/)

---

Made with ❤️ for the vacation rental community