package main

import (
	"context"
	"flag"
	"log"
	"os/signal"
	"syscall"

	"github.com/gordonklaus/portaudio"
)

func main() {
	host := flag.String("host", "localhost", "WebSocket server host")
	port := flag.Int("port", 8080, "WebSocket server port")
	token := flag.String("token", "", "TWILIO_WS_AUTH_TOKEN value")
	flag.Parse()

	portaudio.Initialize()
	defer portaudio.Terminate()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	client := NewClient(*host, *port, *token)
	if err := client.Run(ctx); err != nil {
		log.Fatalf("[AudioClient] Error: %v", err)
	}
}
