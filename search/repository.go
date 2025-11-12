package search

import (
	"afperdomo2/go/cqrs/models"
	"context"
)

type SearchRepository interface {
	Close()
	IndexFeed(ctx context.Context, feed models.Feed) error
	SearchFeeds(ctx context.Context, query string) ([]models.Feed, error)
}

var repository SearchRepository

func SetSearchRepository(r SearchRepository) {
	repository = r
}

func Close() {
	repository.Close()
}

func IndexFeed(ctx context.Context, feed models.Feed) error {
	return repository.IndexFeed(ctx, feed)
}

func SearchFeeds(ctx context.Context, query string) ([]models.Feed, error) {
	return repository.SearchFeeds(ctx, query)
}
