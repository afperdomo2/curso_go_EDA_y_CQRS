package main

import (
	"afperdomo2/go/cqrs/database"
	"afperdomo2/go/cqrs/events"
	"afperdomo2/go/cqrs/repository"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	PostgresDB   string `envconfig:"POSTGRES_DB" required:"true"`
	PostgresUser string `envconfig:"POSTGRES_USER" required:"true"`
	PostgresPass string `envconfig:"POSTGRES_PASS" required:"true"`
	NatsURL      string `envconfig:"NATS_URL" required:"true"`
}

func newRouter() (router *mux.Router) {
	router = mux.NewRouter()
	router.HandleFunc("/feeds", createFeedHandler).Methods(http.MethodPost)
	return
}

func main() {
	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatalf("Failed to parse environment variables: %v", err)
	}

	postgresUrl := fmt.Sprintf("postgres://%s:%s@localhost:5432/%s?sslmode=disable", cfg.PostgresUser, cfg.PostgresPass, cfg.PostgresDB)
	fmt.Printf("🐘 Postgres Address: %s\n", postgresUrl)
	fmt.Printf("📡 NATS URL: %s\n", cfg.NatsURL)

	// 1. Configurar el repositorio de Postgres
	repo, err := database.NewPostgresRepository(postgresUrl)
	if err != nil {
		log.Fatalf("❌ Failed to connect to Postgres: %v", err)
	}
	repository.SetRepository(repo)

	// 2. Configurar el Event Store de NATS
	n, err := events.NewNatsEventStore(cfg.NatsURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to NATS: %v", err)
	}
	events.SetEventStore(n)

	// Asegurarse de cerrar las conexiones al finalizar
	defer events.Close()

	router := newRouter()
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal("❌ Failed to start server: ", err)
	}
}
