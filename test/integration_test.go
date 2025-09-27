package test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/user/search/internal/csvparser"
	"github.com/user/search/internal/opensearch"
	"github.com/user/search/internal/xmlconverter"
)

func TestCSVParserIntegration(t *testing.T) {
	// Create a temporary CSV file
	tmpDir := t.TempDir()
	csvFile := filepath.Join(tmpDir, "test.csv")

	csvContent := `name,age,city,occupation
John Doe,30,New York,Engineer
Jane Smith,25,San Francisco,Designer
Bob Johnson,35,Chicago,Manager`

	err := os.WriteFile(csvFile, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test CSV file: %v", err)
	}

	// Test CSV parsing
	parser := csvparser.NewCSVParser(csvFile)
	records, err := parser.Parse()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	// Validate results
	if len(records) != 3 {
		t.Errorf("Expected 3 records, got %d", len(records))
	}

	// Check first record
	if records[0]["name"] != "John Doe" {
		t.Errorf("Expected name 'John Doe', got '%s'", records[0]["name"])
	}
	if records[0]["age"] != "30" {
		t.Errorf("Expected age '30', got '%s'", records[0]["age"])
	}

	// Check headers
	headers := parser.GetHeaders()
	expectedHeaders := []string{"name", "age", "city", "occupation"}
	if len(headers) != len(expectedHeaders) {
		t.Errorf("Expected %d headers, got %d", len(expectedHeaders), len(headers))
	}
}

func TestXMLConverterIntegration(t *testing.T) {
	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "xml_output")

	// Create test data
	testRecords := []map[string]string{
		{
			"name":       "John Doe",
			"age":        "30",
			"city":       "New York",
			"occupation": "Engineer",
		},
		{
			"name":       "Jane Smith",
			"age":        "25",
			"city":       "San Francisco",
			"occupation": "Designer",
		},
	}

	// Test XML conversion
	converter := xmlconverter.NewXMLConverter(outputDir)
	xmlFiles, err := converter.ConvertBatchToXML(testRecords)
	if err != nil {
		t.Fatalf("Failed to convert to XML: %v", err)
	}

	// Validate results
	if len(xmlFiles) != 2 {
		t.Errorf("Expected 2 XML files, got %d", len(xmlFiles))
	}

	// Check if files exist
	for _, xmlFile := range xmlFiles {
		if _, err := os.Stat(xmlFile); os.IsNotExist(err) {
			t.Errorf("XML file does not exist: %s", xmlFile)
		}

		// Read and validate XML content
		content, err := os.ReadFile(xmlFile)
		if err != nil {
			t.Errorf("Failed to read XML file: %v", err)
			continue
		}

		// Check for XML declaration
		if !contains(string(content), "<?xml version") {
			t.Error("XML file missing XML declaration")
		}

		// Check for record element
		if !contains(string(content), "<record>") {
			t.Error("XML file missing <record> element")
		}
	}
}

func TestOpenSearchDocument(t *testing.T) {
	// Test document creation
	doc := &opensearch.Document{
		ID:       "test-123",
		Content:  "This is test content",
		FilePath: "/path/to/file.xml",
		Metadata: map[string]interface{}{
			"key1": "value1",
			"key2": 42,
		},
		IndexedAt: time.Now(),
	}

	// Validate document fields
	if doc.ID != "test-123" {
		t.Errorf("Expected ID 'test-123', got '%s'", doc.ID)
	}

	if doc.Content != "This is test content" {
		t.Errorf("Expected content 'This is test content', got '%s'", doc.Content)
	}

	if doc.Metadata["key1"] != "value1" {
		t.Errorf("Expected metadata key1='value1', got '%v'", doc.Metadata["key1"])
	}
}

func TestEndToEndWorkflow(t *testing.T) {
	// Skip if not in integration test mode
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=true to run")
	}

	tmpDir := t.TempDir()

	// Step 1: Create CSV file
	csvFile := filepath.Join(tmpDir, "integration.csv")
	csvContent := `product,price,category,stock
Laptop,999.99,Electronics,50
Book,19.99,Media,100
Coffee,4.99,Food,200`

	err := os.WriteFile(csvFile, []byte(csvContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create CSV file: %v", err)
	}

	// Step 2: Parse CSV
	parser := csvparser.NewCSVParser(csvFile)
	records, err := parser.Parse()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(records) != 3 {
		t.Errorf("Expected 3 records, got %d", len(records))
	}

	// Step 3: Convert to XML
	xmlOutputDir := filepath.Join(tmpDir, "xml")
	converter := xmlconverter.NewXMLConverter(xmlOutputDir)
	xmlFiles, err := converter.ConvertBatchToXML(records)
	if err != nil {
		t.Fatalf("Failed to convert to XML: %v", err)
	}

	if len(xmlFiles) != 3 {
		t.Errorf("Expected 3 XML files, got %d", len(xmlFiles))
	}

	// Step 4: Validate XML files
	for i, xmlFile := range xmlFiles {
		content, err := os.ReadFile(xmlFile)
		if err != nil {
			t.Errorf("Failed to read XML file %d: %v", i, err)
			continue
		}

		// Check for expected fields
		if i == 0 && !contains(string(content), "Laptop") {
			t.Error("First XML file should contain 'Laptop'")
		}
	}

	t.Log("End-to-end workflow completed successfully")
}

func BenchmarkCSVParsing(b *testing.B) {
	// Create a larger CSV file for benchmarking
	tmpDir := b.TempDir()
	csvFile := filepath.Join(tmpDir, "benchmark.csv")

	// Generate CSV with many rows
	var csvContent string
	csvContent = "id,name,value,status\n"
	for i := 0; i < 1000; i++ {
		csvContent += fmt.Sprintf("%d,Name_%d,%d,active\n", i, i, i*100)
	}

	err := os.WriteFile(csvFile, []byte(csvContent), 0644)
	if err != nil {
		b.Fatalf("Failed to create benchmark CSV: %v", err)
	}

	parser := csvparser.NewCSVParser(csvFile)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse()
		if err != nil {
			b.Fatalf("Failed to parse CSV: %v", err)
		}
	}
}

func BenchmarkXMLConversion(b *testing.B) {
	tmpDir := b.TempDir()

	// Create test records
	records := make([]map[string]string, 100)
	for i := 0; i < 100; i++ {
		records[i] = map[string]string{
			"id":    fmt.Sprintf("%d", i),
			"name":  fmt.Sprintf("Name_%d", i),
			"value": fmt.Sprintf("%d", i*100),
		}
	}

	converter := xmlconverter.NewXMLConverter(tmpDir)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := converter.ConvertBatchToXML(records)
		if err != nil {
			b.Fatalf("Failed to convert to XML: %v", err)
		}
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr || len(s) > len(substr) && contains(s[1:], substr)
}
