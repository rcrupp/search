package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/user/search/internal/csvparser"
	"github.com/user/search/internal/opensearch"
	"github.com/user/search/internal/tika"
	"github.com/user/search/internal/xmlconverter"
)

func main() {
	// Define command-line flags
	csvFile := flag.String("csv", "", "Path to the CSV file to process")
	outputDir := flag.String("output", "output", "Directory to store XML files")
	indexName := flag.String("index", "csv-documents", "OpenSearch index name")
	opensearchURL := flag.String("opensearch", "http://localhost:9200", "OpenSearch URL")
	tikaURL := flag.String("tika", "http://localhost:9998", "Tika server URL")
	useBulk := flag.Bool("bulk", true, "Use bulk indexing")
	skipTika := flag.Bool("skip-tika", false, "Skip Tika parsing and index XML directly")
	help := flag.Bool("help", false, "Show help message")

	flag.Parse()

	// Show help if requested or if CSV file is not provided
	if *help || *csvFile == "" {
		printUsage()
		if *csvFile == "" {
			fmt.Println("\nError: CSV file path is required")
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Validate CSV file exists
	if _, err := os.Stat(*csvFile); os.IsNotExist(err) {
		log.Fatalf("CSV file does not exist: %s", *csvFile)
	}

	fmt.Println("CSV to OpenSearch Indexer")
	fmt.Println("==========================")
	fmt.Printf("CSV File: %s\n", *csvFile)
	fmt.Printf("Output Directory: %s\n", *outputDir)
	fmt.Printf("OpenSearch URL: %s\n", *opensearchURL)
	fmt.Printf("Tika URL: %s\n", *tikaURL)
	fmt.Printf("Index Name: %s\n", *indexName)
	fmt.Printf("Use Bulk Indexing: %v\n", *useBulk)
	fmt.Printf("Skip Tika: %v\n", *skipTika)
	fmt.Println()

	// Step 1: Parse CSV file
	fmt.Println("Step 1: Parsing CSV file...")
	parser := csvparser.NewCSVParser(*csvFile)
	records, err := parser.Parse()
	if err != nil {
		log.Fatalf("Failed to parse CSV file: %v", err)
	}
	fmt.Printf("Successfully parsed %d records from CSV\n", len(records))

	// Step 2: Convert records to XML files
	fmt.Println("\nStep 2: Converting records to XML files...")
	converter := xmlconverter.NewXMLConverter(*outputDir)
	xmlFiles, err := converter.ConvertBatchToXML(records)
	if err != nil {
		log.Fatalf("Failed to convert records to XML: %v", err)
	}
	fmt.Printf("Successfully created %d XML files\n", len(xmlFiles))

	// Step 3: Initialize OpenSearch indexer
	fmt.Println("\nStep 3: Connecting to OpenSearch...")
	indexer, err := opensearch.NewIndexer([]string{*opensearchURL}, *indexName, false)
	if err != nil {
		log.Fatalf("Failed to create OpenSearch indexer: %v", err)
	}
	defer indexer.Close()
	fmt.Println("Successfully connected to OpenSearch")

	var documents []*opensearch.Document

	if !*skipTika {
		// Step 4: Parse XML files with Tika
		fmt.Println("\nStep 4: Parsing XML files with Tika...")

		// Wait a bit for Tika to be ready if just started
		time.Sleep(2 * time.Second)

		tikaClient, err := tika.NewClient(*tikaURL)
		if err != nil {
			fmt.Printf("Warning: Failed to connect to Tika server: %v\n", err)
			fmt.Println("Falling back to direct XML indexing...")
			*skipTika = true
		} else {
			defer tikaClient.Close()

			parsedDocs, err := tikaClient.ParseXMLFiles(xmlFiles)
			if err != nil {
				fmt.Printf("Warning: Failed to parse XML files with Tika: %v\n", err)
				fmt.Println("Falling back to direct XML indexing...")
				*skipTika = true
			} else {
				fmt.Printf("Successfully parsed %d documents with Tika\n", len(parsedDocs))

				// Convert Tika parsed documents to OpenSearch documents
				for i, pdoc := range parsedDocs {
					doc := &opensearch.Document{
						ID:       fmt.Sprintf("doc_%d_%d", time.Now().Unix(), i),
						Content:  pdoc.Content,
						FilePath: pdoc.FilePath,
						Metadata: make(map[string]interface{}),
					}

					// Convert metadata
					for k, v := range pdoc.Metadata {
						doc.Metadata[k] = v
					}

					// Add original CSV data as metadata
					if i < len(records) {
						for k, v := range records[i] {
							doc.Metadata["csv_"+k] = v
						}
					}

					documents = append(documents, doc)
				}
			}
		}
	}

	// Fallback: If Tika is skipped or failed, index XML content directly
	if *skipTika || len(documents) == 0 {
		fmt.Println("\nIndexing XML files directly (without Tika parsing)...")
		for i, xmlFile := range xmlFiles {
			// Read XML file content
			content, err := os.ReadFile(xmlFile)
			if err != nil {
				fmt.Printf("Warning: Failed to read XML file %s: %v\n", xmlFile, err)
				continue
			}

			doc := &opensearch.Document{
				ID:       fmt.Sprintf("doc_%d_%d", time.Now().Unix(), i),
				Content:  string(content),
				FilePath: xmlFile,
				Metadata: make(map[string]interface{}),
			}

			// Add original CSV data as metadata
			if i < len(records) {
				for k, v := range records[i] {
					doc.Metadata[k] = v
				}
			}

			documents = append(documents, doc)
		}
	}

	// Step 5: Index documents to OpenSearch
	fmt.Printf("\nStep 5: Indexing %d documents to OpenSearch...\n", len(documents))
	if len(documents) == 0 {
		log.Fatalf("No documents to index")
	}

	if *useBulk {
		err = indexer.BulkIndexDocuments(documents)
	} else {
		err = indexer.IndexDocuments(documents)
	}

	if err != nil {
		log.Fatalf("Failed to index documents: %v", err)
	}

	fmt.Println("\n✅ Process completed successfully!")
	fmt.Printf("Indexed %d documents to OpenSearch index '%s'\n", len(documents), *indexName)
	fmt.Printf("XML files are stored in: %s\n", *outputDir)

	// Display sample search query
	fmt.Println("\nYou can now search your documents in OpenSearch Dashboards at http://localhost:5601")
	fmt.Printf("Or use the OpenSearch API: curl -X GET '%s/%s/_search?pretty'\n", *opensearchURL, *indexName)
}

func printUsage() {
	fmt.Println("CSV to OpenSearch Indexer")
	fmt.Println("==========================")
	fmt.Println("\nUsage:")
	fmt.Println("  go run cmd/main.go -csv <path-to-csv-file> [options]")
	fmt.Println("\nRequired:")
	fmt.Println("  -csv string")
	fmt.Println("        Path to the CSV file to process")
	fmt.Println("\nOptions:")
	fmt.Println("  -output string")
	fmt.Println("        Directory to store XML files (default \"output\")")
	fmt.Println("  -index string")
	fmt.Println("        OpenSearch index name (default \"csv-documents\")")
	fmt.Println("  -opensearch string")
	fmt.Println("        OpenSearch URL (default \"http://localhost:9200\")")
	fmt.Println("  -tika string")
	fmt.Println("        Tika server URL (default \"http://localhost:9998\")")
	fmt.Println("  -bulk")
	fmt.Println("        Use bulk indexing (default true)")
	fmt.Println("  -skip-tika")
	fmt.Println("        Skip Tika parsing and index XML directly (default false)")
	fmt.Println("  -help")
	fmt.Println("        Show this help message")
	fmt.Println("\nExample:")
	fmt.Println("  go run cmd/main.go -csv data/sample.csv")
	fmt.Println("  go run cmd/main.go -csv data/sample.csv -index my-index -skip-tika")
	fmt.Println("\nNote: Make sure OpenSearch and Tika are running using docker-compose:")
	fmt.Println("  docker-compose up -d")
}
