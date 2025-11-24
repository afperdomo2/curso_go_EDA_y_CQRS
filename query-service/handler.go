package main

import (
	"afperdomo2/go/cqrs/events"
	"afperdomo2/go/cqrs/models"
	"afperdomo2/go/cqrs/repository"
	"afperdomo2/go/cqrs/search"
	"context"
	"encoding/json"
	"log"
	"net/http"
)

func onCreatedFeed(m events.CreatedFeedMessage) {
	feed := models.Feed{
		ID:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
	}
	if err := search.IndexFeed(context.Background(), feed); err != nil {
		log.Printf("❌ Failed to index feed in Elasticsearch: %v", err)
	}
}

func listFeedshandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	feeds, err := repository.GetAllFeeds(ctx)
	if err != nil {
		http.Error(w, "❌ Failed to search feeds", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(feeds)
}

func searchFeedsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	query := r.URL.Query().Get("q")
	if len(query) == 0 {
		http.Error(w, "❌ Query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	feeds, err := search.SearchFeeds(ctx, query)
	if err != nil {
		http.Error(w, "❌ Failed to search feeds", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(feeds)
}
