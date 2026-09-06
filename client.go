package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"net/url"
	"strconv"

	"github.com/gorilla/websocket"
)

const (
	streamSID  = "LOCAL00000000000000000000000000000"
	accountSID = "AC0000000000000000000000000000local"
	callSID    = "CA0000000000000000000000000000local"
)

// Client orchestrates WebSocket communication with a Twilio Media Streams server.
type Client struct {
	host  string
	port  int
	token string
}

// NewClient creates a new Client.
func NewClient(host string, port int, token string) *Client {
	return &Client{host: host, port: port, token: token}
}

// Run connects to the WebSocket server and starts bidirectional audio streaming.
func (c *Client) Run(ctx context.Context) error {
	u := url.URL{
		Scheme: "ws",
		Host:   fmt.Sprintf("%s:%d", c.host, c.port),
		Path:   "/twilio/media-stream",
	}
	if c.token != "" {
		q := u.Query()
		q.Set("token", c.token)
		u.RawQuery = q.Encode()
	}

	log.Printf("[AudioClient] Connecting to %s ...", u.String())

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, u.String(), nil)
	if err != nil {
		return fmt.Errorf("websocket dial: %w", err)
	}
	defer conn.Close()

	log.Println("[AudioClient] Connected!")

	// Set up audio
	captureCh := make(chan []byte, 100)
	capturer, err := NewCapturer(captureCh)
	if err != nil {
		return fmt.Errorf("capturer: %w", err)
	}
	defer capturer.Close()

	player, err := NewPlayer()
	if err != nil {
		return fmt.Errorf("player: %w", err)
	}
	defer player.Close()

	// Write channel for serializing WebSocket writes
	writeCh := make(chan []byte, 100)

	// Send connected event
	connected := &Envelope{
		Event:    "connected",
		Protocol: "Call",
		Version:  "1.0.0",
	}
	data, _ := marshalEnvelope(connected)
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		return fmt.Errorf("send connected: %w", err)
	}
	log.Println("[AudioClient] → connected")

	// Send start event
	start := &Envelope{
		Event:          "start",
		SequenceNumber: "1",
		StreamSID:      streamSID,
		Start: &StartPayload{
			StreamSID:  streamSID,
			AccountSID: accountSID,
			CallSID:    callSID,
			Tracks:     []string{"inbound"},
			MediaFormat: &MediaFormat{
				Encoding:   "audio/x-mulaw",
				SampleRate: sampleRate,
				Channels:   channels,
			},
		},
	}
	data, _ = marshalEnvelope(start)
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		return fmt.Errorf("send start: %w", err)
	}
	log.Println("[AudioClient] → start")

	// Start audio streams
	if err := capturer.Start(); err != nil {
		return fmt.Errorf("capturer start: %w", err)
	}
	if err := player.Start(); err != nil {
		return fmt.Errorf("player start: %w", err)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Writer goroutine: serializes all WebSocket writes
	go func() {
		for {
			select {
			case msg, ok := <-writeCh:
				if !ok {
					return
				}
				if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
					log.Printf("[AudioClient] write error: %v", err)
					cancel()
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// Sender goroutine: captures mic audio and sends media events
	go func() {
		seq := 2
		chunk := 1
		for {
			select {
			case ulaw, ok := <-captureCh:
				if !ok {
					return
				}
				payload := base64.StdEncoding.EncodeToString(ulaw)
				env := &Envelope{
					Event:          "media",
					SequenceNumber: strconv.Itoa(seq),
					StreamSID:      streamSID,
					Media: &MediaPayload{
						Track:     "inbound",
						Chunk:     strconv.Itoa(chunk),
						Timestamp: strconv.Itoa(chunk * 20),
						Payload:   payload,
					},
				}
				data, _ := marshalEnvelope(env)
				select {
				case writeCh <- data:
				case <-ctx.Done():
					return
				}
				seq++
				chunk++
			case <-ctx.Done():
				return
			}
		}
	}()

	// Receiver goroutine: reads server messages
	errCh := make(chan error, 1)
	go func() {
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				if ctx.Err() != nil {
					errCh <- nil
				} else {
					errCh <- fmt.Errorf("read: %w", err)
				}
				cancel()
				return
			}
			env, err := unmarshalEnvelope(message)
			if err != nil {
				log.Printf("[AudioClient] invalid message: %v", err)
				continue
			}
			switch env.Event {
			case "media":
				if env.Media != nil && env.Media.Payload != "" {
					ulaw, err := base64.StdEncoding.DecodeString(env.Media.Payload)
					if err != nil {
						log.Printf("[AudioClient] decode payload: %v", err)
						continue
					}
					player.Enqueue(ulaw)
				}
			case "clear":
				player.Clear()
				log.Println("[AudioClient] ← clear (flushed playback)")
			case "mark":
				name := ""
				if env.Mark != nil {
					name = env.Mark.Name
				}
				log.Printf("[AudioClient] ← mark: %s", name)
			default:
				log.Printf("[AudioClient] ← %s", env.Event)
			}
		}
	}()

	// Wait for context cancellation (signal or error)
	<-ctx.Done()
	log.Println("\n[AudioClient] Shutting down ...")

	// Send stop event directly (writeCh may be closed)
	stop := &Envelope{
		Event:     "stop",
		StreamSID: streamSID,
		Stop: &StopPayload{
			AccountSID: accountSID,
			CallSID:    callSID,
		},
	}
	data, _ = marshalEnvelope(stop)
	_ = conn.WriteMessage(websocket.TextMessage, data)
	log.Println("[AudioClient] → stop")

	_ = capturer.Stop()
	_ = player.Stop()

	log.Println("[AudioClient] Done.")
	return nil
}
