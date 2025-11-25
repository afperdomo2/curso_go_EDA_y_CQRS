package database

import (
	"afperdomo2/go/cqrs/models"
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(url string) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}
	// Verificar que la conexión sea válida realizando un ping
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Close() error {
	// Cierra la conexión a la base de datos
	if r.db != nil {
		return r.db.Close()
	}
	return nil // Si no hay conexión, retorna nil
}

func (r *PostgresRepository) CreateFeed(ctx context.Context, feed *models.Feed) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO feeds (id, title, description) VALUES ($1, $2, $3)`,
		feed.ID, feed.Title, feed.Description)
	return err
}

func (r *PostgresRepository) GetAllFeeds(ctx context.Context) ([]*models.Feed, error) {
	query := `SELECT id, title, description, created_at, updated_at FROM feeds`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feeds []*models.Feed
	for rows.Next() {
		var feed models.Feed
		if err := rows.Scan(&feed.ID, &feed.Title, &feed.Description, &feed.CreatedAt, &feed.UpdatedAt); err != nil {
			return nil, err
		}
		feeds = append(feeds, &feed)
	}
	return feeds, nil
}
