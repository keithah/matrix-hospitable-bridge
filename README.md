# Matrix-Hospitable Bridge

A Matrix bridge for Hospitable short-term rental management platform, built using the mautrix-go bridgev2 framework. This bridge allows you to receive Hospitable messages and notifications directly in Matrix rooms.

## Features

- **Real-time message sync**: Receive Hospitable guest messages in Matrix
- **Double puppeting**: Host messages appear as sent by you (not as guest messages)
- **Property-based rooms**: Separate Matrix rooms for each property
- **Guest information**: Display actual guest names and avatars
- **Backfill support**: Retrieve message history when joining rooms
- **Auto-join rooms**: Automatically join property rooms on sync
- **Stable websocket**: Reliable connection using bridgev2 framework

## Requirements

- Go 1.21 or later
- Matrix homeserver (Synapse, Dendrite, etc.)
- Hospitable account with API access
- Personal Access Token from Hospitable

## Installation

1. Clone the repository:
```bash
git clone https://github.com/your-username/matrix-hospitable-bridge.git
cd matrix-hospitable-bridge
```

2. Build the bridge:
```bash
go build -tags nocrypto,noimages -o mautrix-hospitable cmd/mautrix-hospitable/main.go
```

## Configuration

1. Copy the example configuration:
```bash
cp config.example.yaml config.yaml
```

2. Edit `config.yaml` with your homeserver details and permissions

3. Generate registration file:
```bash
./mautrix-hospitable -g
```

4. Add the registration file to your Matrix homeserver configuration and restart it

### Beeper Configuration

For Beeper Cloud users, a pre-configured setup is available:

1. Use the provided `config_beeper_new.yaml` for Beeper Cloud
2. Build debug binary: `go build -tags nocrypto,noimages -o mautrix-hospitable-debug cmd/mautrix-hospitable/main.go`
3. Run with: `./mautrix-hospitable-debug -c config_beeper_new.yaml`

This configuration includes proper bridgev2 settings and resolved encryption compatibility issues.

## Usage

1. Start the bridge:
```bash
./mautrix-hospitable
```

2. Start a chat with the bridge bot (`@hospitablebot:your-server.com`)

3. Use the `login` command and provide your Hospitable Personal Access Token when prompted

4. Use the `sync` command to sync your properties and start receiving messages

### Available Commands

- `help` - Show available commands
- `login` - Authenticate with Hospitable (you'll be prompted for your PAT)
- `sync` - Sync properties and messages from Hospitable
- `logout` - Disconnect from Hospitable

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes and add tests
4. Commit your changes (`git commit -m 'Add amazing feature'`)
5. Push to the branch (`git push origin feature/amazing-feature`)
6. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Related Projects

- [hospitable-go](https://github.com/keithah/hospitable-go) - Go SDK for Hospitable API
- [mautrix-go](https://github.com/mautrix/go) - Matrix bridge framework