package tika

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/go-tika/tika"
)

// Client wraps the Tika client for document parsing
type Client struct {
	client *tika.Client
	url    string
}

// ParsedDocument represents the result of parsing a document with Tika
type ParsedDocument struct {
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata"`
	FilePath string            `json:"filepath"`
}

// NewClient creates a new Tika client
func NewClient(tikaURL string) (*Client, error) {
	// Create a new Tika client
	client := tika.NewClient(nil, tikaURL)

	// Test connection with a simple ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Try to get the Tika version to verify connection
	version, err := client.Version(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Tika server at %s: %w", tikaURL, err)
	}

	fmt.Printf("Connected to Tika server version: %s\n", version)

	return &Client{
		client: client,
		url:    tikaURL,
	}, nil
}

// ParseXMLFile parses an XML file using Tika
func (c *Client) ParseXMLFile(filepath string) (*ParsedDocument, error) {
	// Read the file
	fileContent, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filepath, err)
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Parse the document
	parsedContent, err := c.client.Parse(ctx, bytes.NewReader(fileContent))
	if err != nil {
		return nil, fmt.Errorf("failed to parse file with Tika: %w", err)
	}

	// Get metadata
	metaString, err := c.client.Meta(ctx, bytes.NewReader(fileContent))
	if err != nil {
		// If metadata extraction fails, continue with empty metadata
		metaString = ""
	}

	// Convert metadata string to map (simplified - Tika returns metadata as string)
	meta := make(map[string]string)
	if metaString != "" {
		meta["raw_metadata"] = metaString
	}

	return &ParsedDocument{
		Content:  parsedContent,
		Metadata: meta,
		FilePath: filepath,
	}, nil
}

// ParseXMLFiles parses multiple XML files
func (c *Client) ParseXMLFiles(filepaths []string) ([]*ParsedDocument, error) {
	var documents []*ParsedDocument

	for _, filepath := range filepaths {
		doc, err := c.ParseXMLFile(filepath)
		if err != nil {
			fmt.Printf("Warning: failed to parse %s: %v\n", filepath, err)
			continue
		}
		documents = append(documents, doc)
	}

	if len(documents) == 0 {
		return nil, fmt.Errorf("no documents were successfully parsed")
	}

	return documents, nil
}

// Close closes the Tika client connection
func (c *Client) Close() error {
	// The go-tika client doesn't require explicit closing
	// but we include this method for interface consistency
	return nil
}
