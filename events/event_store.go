package events

import (
	"afperdomo2/go/cqrs/models"
	"context"
)

type EventStore interface {
	Close()
	PublishCreatedFeedMessage(ctx context.Context, feed *models.Feed) error
	SubscribeCreatedFeedMessage(ctx context.Context) (<-chan CreatedFeedMessage, error)
	OnCreatedFeedMessage(f func(CreatedFeedMessage)) error
}

var eventStore EventStore

func SetEventStore(es EventStore) {
	eventStore = es
}

func Close() {
	eventStore.Close()
}

func PublishCreatedFeedMessage(ctx context.Context, feed *models.Feed) error {
	return eventStore.PublishCreatedFeedMessage(ctx, feed)
}

func SubscribeCreatedFeedMessage(ctx context.Context) (<-chan CreatedFeedMessage, error) {
	return eventStore.SubscribeCreatedFeedMessage(ctx)
}

func OnCreatedFeedMessage(f func(CreatedFeedMessage)) error {
	return eventStore.OnCreatedFeedMessage(f)
}
