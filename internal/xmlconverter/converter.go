package xmlconverter

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// XMLConverter handles conversion of map data to XML files
type XMLConverter struct {
	outputDir string
}

// NewXMLConverter creates a new XML converter instance
func NewXMLConverter(outputDir string) *XMLConverter {
	return &XMLConverter{
		outputDir: outputDir,
	}
}

// Record represents a generic XML record structure
type Record struct {
	XMLName xml.Name
	Fields  []Field `xml:",any"`
}

// Field represents a field in the XML structure
type Field struct {
	XMLName xml.Name
	Value   string `xml:",chardata"`
}

// ConvertToXML converts a map to an XML file
func (c *XMLConverter) ConvertToXML(data map[string]string, index int) (string, error) {
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(c.outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create XML structure
	record := Record{
		XMLName: xml.Name{Local: "record"},
		Fields:  make([]Field, 0, len(data)),
	}

	// Convert map to XML fields
	for key, value := range data {
		// Sanitize key for XML element name
		sanitizedKey := sanitizeXMLName(key)
		field := Field{
			XMLName: xml.Name{Local: sanitizedKey},
			Value:   value,
		}
		record.Fields = append(record.Fields, field)
	}

	// Marshal to XML
	output, err := xml.MarshalIndent(record, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal to XML: %w", err)
	}

	// Add XML declaration
	xmlContent := xml.Header + string(output)

	// Generate filename
	filename := fmt.Sprintf("record_%d.xml", index)
	filepath := filepath.Join(c.outputDir, filename)

	// Write to file
	if err := os.WriteFile(filepath, []byte(xmlContent), 0644); err != nil {
		return "", fmt.Errorf("failed to write XML file: %w", err)
	}

	return filepath, nil
}

// ConvertBatchToXML converts multiple records to XML files
func (c *XMLConverter) ConvertBatchToXML(records []map[string]string) ([]string, error) {
	var filepaths []string

	for i, record := range records {
		filepath, err := c.ConvertToXML(record, i+1)
		if err != nil {
			return filepaths, fmt.Errorf("failed to convert record %d: %w", i+1, err)
		}
		filepaths = append(filepaths, filepath)
	}

	return filepaths, nil
}

// sanitizeXMLName converts a string to a valid XML element name
func sanitizeXMLName(name string) string {
	// Replace spaces with underscores
	name = strings.ReplaceAll(name, " ", "_")

	// Replace other non-alphanumeric characters with underscores
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, name)

	// Ensure the name doesn't start with a number or dash
	if len(name) > 0 && (name[0] >= '0' && name[0] <= '9' || name[0] == '-') {
		name = "field_" + name
	}

	// If empty, provide a default name
	if name == "" {
		name = "field"
	}

	return name
}
