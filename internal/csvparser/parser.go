package csvparser

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

// CSVParser handles CSV file parsing operations
type CSVParser struct {
	filepath string
	headers  []string
}

// NewCSVParser creates a new CSV parser instance
func NewCSVParser(filepath string) *CSVParser {
	return &CSVParser{
		filepath: filepath,
	}
}

// Parse reads the CSV file and returns a slice of maps representing each row
func (p *CSVParser) Parse() ([]map[string]string, error) {
	file, err := os.Open(p.filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Read the header row
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV headers: %w", err)
	}
	p.headers = headers

	var records []map[string]string

	// Read remaining rows
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV row: %w", err)
		}

		// Create a map for this row
		record := make(map[string]string)
		for i, header := range headers {
			if i < len(row) {
				record[header] = row[i]
			} else {
				record[header] = ""
			}
		}
		records = append(records, record)
	}

	return records, nil
}

// GetHeaders returns the CSV headers
func (p *CSVParser) GetHeaders() []string {
	return p.headers
}
