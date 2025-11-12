package events

import (
	"afperdomo2/go/cqrs/models"
	"bytes"
	"context"
	"encoding/gob"

	"github.com/nats-io/nats.go"
)

type NatsEventStore struct {
	conn            *nats.Conn
	feedCreatedSub  *nats.Subscription
	feedCreatedChan chan CreatedFeedMessage
}

func NewNatsEventStore(url string) (*NatsEventStore, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	return &NatsEventStore{
		conn: conn,
	}, nil
}

func (n *NatsEventStore) Close() {
	if n.conn != nil {
		n.conn.Close()
	}
	if n.feedCreatedSub != nil {
		n.feedCreatedSub.Unsubscribe()
	}
	close(n.feedCreatedChan)
}

func (n *NatsEventStore) encodeMessage(m Message) ([]byte, error) {
	b := bytes.Buffer{}
	err := gob.NewEncoder(&b).Encode(m)
	if err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func (n *NatsEventStore) decodeMessage(data []byte, m Message) error {
	b := bytes.Buffer{}
	b.Write(data)
	return gob.NewDecoder(&b).Decode(m)
}

func (n *NatsEventStore) PublishCreatedFeedMessage(ctx context.Context, feed *models.Feed) error {
	msg := &CreatedFeedMessage{
		ID:          feed.ID,
		Title:       feed.Title,
		Description: feed.Description,
		CreatedAt:   feed.CreatedAt,
		UpdatedAt:   feed.UpdatedAt,
	}
	data, err := n.encodeMessage(msg)
	if err != nil {
		return err
	}
	return n.conn.Publish(msg.Type(), data)
}

func (n *NatsEventStore) OnCreatedFeedMessage(f func(CreatedFeedMessage)) (err error) {
	msg := CreatedFeedMessage{}
	n.feedCreatedSub, err = n.conn.Subscribe(msg.Type(), func(m *nats.Msg) {
		n.decodeMessage(m.Data, &msg)
		f(msg)
	})
	return err
}

func (n *NatsEventStore) SubscribeCreatedFeedMessage(ctx context.Context) (<-chan CreatedFeedMessage, error) {
	n.feedCreatedChan = make(chan CreatedFeedMessage, 64)
	msg := CreatedFeedMessage{}
	var err error
	n.feedCreatedSub, err = n.conn.Subscribe(msg.Type(), func(m *nats.Msg) {
		n.decodeMessage(m.Data, &msg)
		n.feedCreatedChan <- msg
	})
	if err != nil {
		return nil, err
	}
	return n.feedCreatedChan, nil
}
