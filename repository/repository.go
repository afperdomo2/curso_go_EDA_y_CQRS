package repository

import (
	"afperdomo2/go/cqrs/models"
	"context"
)

type Repository interface {
	Close() error
	CreateFeed(ctx context.Context, feed *models.Feed) error
	GetAllFeeds(ctx context.Context) ([]*models.Feed, error)
}

var repository Repository

func SetRepository(repo Repository) {
	repository = repo
}

func Close() {
	repository.Close()
}

func CreateFeed(ctx context.Context, feed *models.Feed) error {
	return repository.CreateFeed(ctx, feed)
}

func GetAllFeeds(ctx context.Context) ([]*models.Feed, error) {
	return repository.GetAllFeeds(ctx)
}
