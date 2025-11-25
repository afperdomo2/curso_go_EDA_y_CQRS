package main

import (
	"afperdomo2/go/cqrs/database"
	"afperdomo2/go/cqrs/events"
	"afperdomo2/go/cqrs/repository"
	"afperdomo2/go/cqrs/search"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	PostgresHost string `envconfig:"POSTGRES_HOST" default:"localhost"`
	PostgresDB   string `envconfig:"POSTGRES_DB" required:"true"`
	PostgresUser string `envconfig:"POSTGRES_USER" required:"true"`
	PostgresPass string `envconfig:"POSTGRES_PASSWORD" required:"true"`
	NatsURL      string `envconfig:"NATS_URL" required:"true"`
	ElasticURL   string `envconfig:"ELASTIC_URL" required:"true"`
}

func newRouter() (router *mux.Router) {
	router = mux.NewRouter()
	router.HandleFunc("/feeds", listFeedshandler).Methods(http.MethodGet)
	router.HandleFunc("/feeds/search", searchFeedsHandler).Methods(http.MethodGet)
	return
}

func main() {
	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatalf("Failed to parse environment variables: %v", err)
	}

	postgresUrl := fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable", cfg.PostgresUser, cfg.PostgresPass, cfg.PostgresHost, cfg.PostgresDB)
	fmt.Printf("🐘 Postgres Address: %s\n", postgresUrl)

	// 1. Configurar el repositorio de Postgres
	repo, err := database.NewPostgresRepository(postgresUrl)
	if err != nil {
		log.Fatalf("❌ Failed to connect to Postgres: %v", err)
	}
	repository.SetRepository(repo)

	// 2. Configurar el Event Store de NATS
	fmt.Printf("📡 NATS URL: %s\n", cfg.NatsURL)
	n, err := events.NewNatsEventStore(cfg.NatsURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to NATS: %v", err)
	}

	err = n.OnCreatedFeedMessage(onCreatedFeed)

	if err != nil {
		log.Fatalf("❌ Failed to subscribe to created feed events: %v", err)
	}

	events.SetEventStore(n)
	defer events.Close()

	// 3. Configurar el cliente de Elasticsearch
	fmt.Printf("🔍 Elasticsearch URL: %s\n", cfg.ElasticURL)
	esClient, err := search.NewElasticSearchRepository(cfg.ElasticURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to Elasticsearch: %v", err)
	}
	search.SetSearchRepository(esClient)
	defer esClient.Close()

	// 4. Iniciar el servidor HTTP
	router := newRouter()
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal("❌ Failed to start server: ", err)
	}
}
