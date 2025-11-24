package main

import (
	"afperdomo2/go/cqrs/events"
	"afperdomo2/go/cqrs/models"
	"afperdomo2/go/cqrs/repository"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/segmentio/ksuid"
)

type CreateFeedRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func createFeedHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateFeedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "❌ Invalid request payload", http.StatusBadRequest)
		return
	}

	id, err := ksuid.NewRandom()
	if err != nil {
		http.Error(w, "❌ Failed to generate feed ID", http.StatusInternalServerError)
		return
	}

	feed := &models.Feed{
		ID:          id.String(),
		Title:       req.Title,
		Description: req.Description,
		CreatedAt:   time.Now().UTC(),
	}
	if err := repository.CreateFeed(r.Context(), feed); err != nil {
		http.Error(w, "❌ Failed to create feed", http.StatusInternalServerError)
		return
	}

	if err := events.PublishCreatedFeedMessage(r.Context(), feed); err != nil {
		log.Printf("❌ Failed to publish created feed event: %v", err)
	}
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(feed)
}
