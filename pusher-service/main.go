package main

import (
	"afperdomo2/go/cqrs/events"
	"fmt"
	"log"
	"net/http"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	NatsURL string `envconfig:"NATS_URL" required:"true"`
}

func main() {
	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatalf("Failed to parse environment variables: %v", err)
	}

	hub := NewHub()

	// 1. Configurar el Event Store de NATS
	fmt.Printf("📡 NATS URL: %s\n", cfg.NatsURL)
	n, err := events.NewNatsEventStore(cfg.NatsURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to NATS: %v", err)
	}

	err = n.OnCreatedFeedMessage(func(m events.CreatedFeedMessage) {
		hub.Broadcast(newCreatedFeedMessage(m.ID, m.Title, m.Description, m.CreatedAt), nil)
	})
	if err != nil {
		log.Fatalf("❌ Failed to subscribe to CreatedFeedMessage: %v", err)
	}

	events.SetEventStore(n)
	defer events.Close()

	go hub.Run()

	// 2. Iniciar el servidor HTTP
	fmt.Println("🚀 Pusher Service listening on :8080")
	http.HandleFunc("/feeds/ws", hub.HandleWebSocket)
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("❌ Failed to start HTTP server: %v", err)
	}
}
