package opensearch

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	opensearch "github.com/opensearch-project/opensearch-go/v2"
	"github.com/opensearch-project/opensearch-go/v2/opensearchapi"
)

// Indexer handles indexing documents to OpenSearch
type Indexer struct {
	client    *opensearch.Client
	indexName string
}

// Document represents a document to be indexed in OpenSearch
type Document struct {
	ID        string                 `json:"id"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata"`
	FilePath  string                 `json:"filepath"`
	IndexedAt time.Time              `json:"indexed_at"`
}

// NewIndexer creates a new OpenSearch indexer
func NewIndexer(addresses []string, indexName string, useHTTPS bool) (*Indexer, error) {
	// Configure the client
	cfg := opensearch.Config{
		Addresses: addresses,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // For local development
			},
		},
	}

	// Create the client
	client, err := opensearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenSearch client: %w", err)
	}

	// Test connection
	res, err := client.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to OpenSearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("OpenSearch returned error: %s", res.String())
	}

	indexer := &Indexer{
		client:    client,
		indexName: indexName,
	}

	// Create index if it doesn't exist
	if err := indexer.createIndex(); err != nil {
		return nil, err
	}

	return indexer, nil
}

// createIndex creates the index with appropriate mappings if it doesn't exist
func (i *Indexer) createIndex() error {
	// Check if index exists
	exists, err := i.indexExists()
	if err != nil {
		return err
	}

	if exists {
		fmt.Printf("Index '%s' already exists\n", i.indexName)
		return nil
	}

	// Define index mappings
	mapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type": "keyword",
				},
				"content": map[string]interface{}{
					"type":     "text",
					"analyzer": "standard",
				},
				"filepath": map[string]interface{}{
					"type": "keyword",
				},
				"indexed_at": map[string]interface{}{
					"type": "date",
				},
				"metadata": map[string]interface{}{
					"type":    "object",
					"dynamic": true,
				},
			},
		},
		"settings": map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
	}

	// Convert mapping to JSON
	body, err := json.Marshal(mapping)
	if err != nil {
		return fmt.Errorf("failed to marshal index mapping: %w", err)
	}

	// Create index
	req := opensearchapi.IndicesCreateRequest{
		Index: i.indexName,
		Body:  bytes.NewReader(body),
	}

	res, err := req.Do(context.Background(), i.client)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to create index: %s", res.String())
	}

	fmt.Printf("Successfully created index '%s'\n", i.indexName)
	return nil
}

// indexExists checks if the index exists
func (i *Indexer) indexExists() (bool, error) {
	req := opensearchapi.IndicesExistsRequest{
		Index: []string{i.indexName},
	}

	res, err := req.Do(context.Background(), i.client)
	if err != nil {
		return false, fmt.Errorf("failed to check index existence: %w", err)
	}
	defer res.Body.Close()

	return res.StatusCode == 200, nil
}

// IndexDocument indexes a single document to OpenSearch
func (i *Indexer) IndexDocument(doc *Document) error {
	// Set indexed timestamp
	doc.IndexedAt = time.Now()

	// Generate document ID if not provided
	if doc.ID == "" {
		doc.ID = fmt.Sprintf("doc_%d", time.Now().UnixNano())
	}

	// Convert document to JSON
	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	// Index the document
	req := opensearchapi.IndexRequest{
		Index:      i.indexName,
		DocumentID: doc.ID,
		Body:       bytes.NewReader(body),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), i.client)
	if err != nil {
		return fmt.Errorf("failed to index document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to index document: %s", res.String())
	}

	fmt.Printf("Successfully indexed document with ID: %s\n", doc.ID)
	return nil
}

// IndexDocuments indexes multiple documents to OpenSearch
func (i *Indexer) IndexDocuments(docs []*Document) error {
	for _, doc := range docs {
		if err := i.IndexDocument(doc); err != nil {
			fmt.Printf("Warning: failed to index document: %v\n", err)
			continue
		}
	}
	return nil
}

// BulkIndexDocuments performs bulk indexing of documents
func (i *Indexer) BulkIndexDocuments(docs []*Document) error {
	if len(docs) == 0 {
		return fmt.Errorf("no documents to index")
	}

	// Prepare bulk request body
	var bulkBody []string

	for _, doc := range docs {
		// Set indexed timestamp
		doc.IndexedAt = time.Now()

		// Generate document ID if not provided
		if doc.ID == "" {
			doc.ID = fmt.Sprintf("doc_%d", time.Now().UnixNano())
		}

		// Create action metadata
		action := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": i.indexName,
				"_id":    doc.ID,
			},
		}

		actionJSON, err := json.Marshal(action)
		if err != nil {
			return fmt.Errorf("failed to marshal action: %w", err)
		}

		docJSON, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("failed to marshal document: %w", err)
		}

		bulkBody = append(bulkBody, string(actionJSON))
		bulkBody = append(bulkBody, string(docJSON))
	}

	// Join with newlines
	body := strings.Join(bulkBody, "\n") + "\n"

	// Create bulk request
	req := opensearchapi.BulkRequest{
		Body:    strings.NewReader(body),
		Refresh: "true",
	}

	res, err := req.Do(context.Background(), i.client)
	if err != nil {
		return fmt.Errorf("failed to perform bulk indexing: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk indexing failed: %s", res.String())
	}

	// Parse response to check for errors
	var bulkResponse map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&bulkResponse); err != nil {
		return fmt.Errorf("failed to decode bulk response: %w", err)
	}

	if errors, ok := bulkResponse["errors"].(bool); ok && errors {
		return fmt.Errorf("some documents failed to index, check OpenSearch logs")
	}

	fmt.Printf("Successfully bulk indexed %d documents\n", len(docs))
	return nil
}

// Search performs a search query on the index
func (i *Indexer) Search(query string) ([]Document, error) {
	// Build the search query
	searchQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"content", "metadata.*"},
			},
		},
		"size": 100,
	}

	// Convert query to JSON
	queryBody, err := json.Marshal(searchQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search query: %w", err)
	}

	// Create search request
	req := opensearchapi.SearchRequest{
		Index: []string{i.indexName},
		Body:  bytes.NewReader(queryBody),
	}

	res, err := req.Do(context.Background(), i.client)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search failed: %s", res.String())
	}

	// Parse response
	var searchResponse map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	// Extract documents from hits
	var documents []Document
	if hits, ok := searchResponse["hits"].(map[string]interface{}); ok {
		if hitsArray, ok := hits["hits"].([]interface{}); ok {
			for _, hit := range hitsArray {
				if hitMap, ok := hit.(map[string]interface{}); ok {
					if source, ok := hitMap["_source"].(map[string]interface{}); ok {
						// Convert source to Document
						docJSON, _ := json.Marshal(source)
						var doc Document
						if err := json.Unmarshal(docJSON, &doc); err == nil {
							documents = append(documents, doc)
						}
					}
				}
			}
		}
	}

	return documents, nil
}

// DeleteIndex deletes the index
func (i *Indexer) DeleteIndex() error {
	req := opensearchapi.IndicesDeleteRequest{
		Index: []string{i.indexName},
	}

	res, err := req.Do(context.Background(), i.client)
	if err != nil {
		return fmt.Errorf("failed to delete index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to delete index: %s", res.String())
	}

	fmt.Printf("Successfully deleted index '%s'\n", i.indexName)
	return nil
}

// Close closes the indexer (cleanup if needed)
func (i *Indexer) Close() error {
	// OpenSearch client doesn't require explicit closing
	return nil
}
