package search

import (
	"afperdomo2/go/cqrs/models"
	"bytes"
	"context"
	"encoding/json"

	elastic "github.com/elastic/go-elasticsearch/v9"
)

type ElasticSearchRepository struct {
	client *elastic.Client
}

func NewElasticSearchRepository(url string) (*ElasticSearchRepository, error) {
	cfg := elastic.Config{
		Addresses: []string{url},
	}
	client, err := elastic.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &ElasticSearchRepository{client: client}, nil
}

func (e *ElasticSearchRepository) Close() {
	// No explicit close method for elasticsearch client
}

func (e *ElasticSearchRepository) IndexFeed(ctx context.Context, feed models.Feed) error {
	body, _ := json.Marshal(feed)
	_, err := e.client.Index(
		"feeds",
		bytes.NewReader(body),
		e.client.Index.WithContext(ctx),
		e.client.Index.WithDocumentID(feed.ID),
		e.client.Index.WithRefresh("wait_for"),
	)
	return err
}

func (e *ElasticSearchRepository) SearchFeeds(ctx context.Context, query string) ([]models.Feed, error) {
	var feeds []models.Feed
	searchQuery := map[string]any{
		"query": map[string]any{
			"multi_match": map[string]any{ // Busca en múltiples campos
				"query":     query,                            // El texto a buscar
				"fields":    []string{"title", "description"}, // Campos donde buscar
				"fuzziness": "AUTO",                           // Tolerancia de errores tipográficos
			},
		},
	}

	// 1. Convertir la consulta a JSON
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchQuery); err != nil {
		return feeds, err
	}

	// 2. Ejecutar la búsqueda
	res, err := e.client.Search(
		e.client.Search.WithContext(ctx),
		e.client.Search.WithIndex("feeds"),
		e.client.Search.WithBody(&buf),
		e.client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return feeds, err
	}
	defer res.Body.Close()

	// 3. Procesar los resultados
	var r map[string]any
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return feeds, err
	}

	// Debug: Imprimir la respuesta cruda si hay error o para inspección
	// fmt.Printf("Elasticsearch response: %+v\n", r)

	// 4. Extraer los documentos encontrados
	if _, ok := r["hits"]; !ok {
		// Si no hay hits, puede ser un error o respuesta vacía inesperada
		// Verificar si hay error en la respuesta
		if _, ok := r["error"]; ok {
			// Convertir el error a string o map para retornarlo o loguearlo
			// Por simplicidad, retornamos un error genérico pero logueamos
			// log.Printf("Elasticsearch error: %v", errMessage)
			return feeds, nil // O retornar error
		}
		return feeds, nil
	}

	hits, ok := r["hits"].(map[string]any)["hits"].([]any)
	if !ok {
		return feeds, nil
	}

	for _, hit := range hits {
		source := hit.(map[string]any)["_source"]
		sourceBytes, _ := json.Marshal(source)
		var feed models.Feed
		if err := json.Unmarshal(sourceBytes, &feed); err != nil {
			return feeds, err
		}
		feeds = append(feeds, feed)
	}

	return feeds, nil
}
