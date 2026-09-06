# twilio-emulator

A local audio client that speaks [Twilio Media Streams](https://www.twilio.com/docs/voice/media-streams) protocol over WebSocket. It captures audio from your microphone, encodes it as G.711 μ-law, and sends it to a WebSocket server. Audio received from the server is decoded and played through your speakers.

## Prerequisites

- Go 1.22+
- PortAudio library

```bash
# macOS
brew install portaudio
```

## Build

```bash
make build
```

## Usage

```bash
./twilio-emulator --host localhost --port 8080 --token YOUR_TOKEN
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--host` | `localhost` | WebSocket server host |
| `--port` | `8080` | WebSocket server port |
| `--token` | (none) | Authentication token (sent as query parameter) |

## Audio Format

- **Encoding**: G.711 μ-law (`audio/x-mulaw`)
- **Sample Rate**: 8000 Hz
- **Channels**: 1 (mono)
- **Chunk Size**: 160 samples (20ms)

Audio payloads are base64-encoded in the JSON messages, following the Twilio Media Streams specification.

## Protocol

The client connects to `ws://<host>:<port>/twilio/media-stream` and exchanges JSON messages:

1. **connected** → Sent on connection
2. **start** → Begins the media stream
3. **media** → Audio chunks (bidirectional)
4. **clear** ← Flushes playback queue
5. **stop** → Sent on shutdown

## License

MIT
