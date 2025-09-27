#!/bin/bash

# CSV to OpenSearch Indexer - Demo Script
# ========================================
# This script demonstrates the complete workflow of the CSV to OpenSearch indexer

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
MAGENTA='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color
BOLD='\033[1m'

# Functions
print_step() {
    echo ""
    echo -e "${CYAN}${BOLD}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${CYAN}${BOLD}Step $1: $2${NC}"
    echo -e "${CYAN}${BOLD}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
}

print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

print_info() {
    echo -e "${YELLOW}➜${NC} $1"
}

print_highlight() {
    echo -e "${MAGENTA}★${NC} $1"
}

pause_demo() {
    echo ""
    echo -e "${BLUE}Press Enter to continue...${NC}"
    read -r
}

# Demo header
clear
echo -e "${BOLD}"
echo "╔══════════════════════════════════════════════════════════╗"
echo "║                                                          ║"
echo "║     CSV to OpenSearch Indexer - Live Demo               ║"
echo "║                                                          ║"
echo "║     This demo will:                                     ║"
echo "║     • Start OpenSearch and Tika services                ║"
echo "║     • Process CSV files into XML                        ║"
echo "║     • Parse XML with Apache Tika                        ║"
echo "║     • Index documents to OpenSearch                     ║"
echo "║     • Demonstrate search capabilities                   ║"
echo "║                                                          ║"
echo "╚══════════════════════════════════════════════════════════╝"
echo -e "${NC}"

pause_demo

# Step 1: Check prerequisites
print_step "1" "Checking Prerequisites"

check_command() {
    if command -v $1 &> /dev/null; then
        print_success "$2 is installed"
        return 0
    else
        print_error "$2 is not installed"
        return 1
    fi
}

PREREQS_OK=true
check_command "go" "Go" || PREREQS_OK=false
check_command "docker" "Docker" || PREREQS_OK=false

if command -v docker-compose &> /dev/null || docker compose version &> /dev/null 2>&1; then
    print_success "Docker Compose is installed"
else
    print_error "Docker Compose is not installed"
    PREREQS_OK=false
fi

check_command "curl" "curl" || PREREQS_OK=false
check_command "jq" "jq (optional for pretty JSON)" || true

if [ "$PREREQS_OK" = false ]; then
    echo ""
    print_error "Some prerequisites are missing. Please install them first."
    exit 1
fi

pause_demo

# Step 2: Start Docker services
print_step "2" "Starting Docker Services"

print_info "Starting OpenSearch and Tika containers..."
if command -v docker-compose &> /dev/null; then
    docker-compose up -d
else
    docker compose up -d
fi

print_info "Waiting for services to initialize (30 seconds)..."
for i in {1..30}; do
    printf "."
    sleep 1
done
echo ""

# Check service health
echo ""
print_info "Checking service status..."

if curl -s http://localhost:9200 > /dev/null 2>&1; then
    print_success "OpenSearch is running at http://localhost:9200"
    curl -s http://localhost:9200 | jq -r '.tagline' 2>/dev/null || curl -s http://localhost:9200 | grep -o '"tagline"[^,]*'
else
    print_error "OpenSearch is not responding"
fi

if curl -s http://localhost:9998/version > /dev/null 2>&1; then
    print_success "Tika Server is running at http://localhost:9998"
    echo -n "  Version: "
    curl -s http://localhost:9998/version | jq -r '.software' 2>/dev/null || echo "Tika Server"
else
    print_error "Tika Server is not responding"
fi

if curl -s http://localhost:5601/api/status > /dev/null 2>&1; then
    print_success "OpenSearch Dashboards is running at http://localhost:5601"
else
    print_info "OpenSearch Dashboards is still starting up..."
fi

pause_demo

# Step 3: Build the application
print_step "3" "Building the Application"

print_info "Downloading Go dependencies..."
go mod download

print_info "Building csv-indexer..."
go build -o bin/csv-indexer cmd/main.go
print_success "Application built: bin/csv-indexer"

pause_demo

# Step 4: Display sample data
print_step "4" "Sample Data Overview"

print_info "Available CSV files:"
for csv_file in data/*.csv; do
    if [ -f "$csv_file" ]; then
        filename=$(basename "$csv_file")
        line_count=$(wc -l < "$csv_file")
        print_highlight "$filename ($line_count lines)"

        # Show first few lines
        echo -e "${CYAN}  First 3 lines:${NC}"
        head -n 3 "$csv_file" | while IFS= read -r line; do
            echo "    $line"
        done
    fi
done

pause_demo

# Step 5: Process the sample employee data
print_step "5" "Processing Employee Data (sample.csv)"

print_info "Running indexer for sample.csv..."
./bin/csv-indexer -csv data/sample.csv -index employee-records

print_highlight "Employee records have been indexed!"

pause_demo

# Step 6: Process the product catalog
print_step "6" "Processing Product Catalog (products.csv)"

if [ -f "data/products.csv" ]; then
    print_info "Running indexer for products.csv..."
    ./bin/csv-indexer -csv data/products.csv -index product-catalog

    print_highlight "Product catalog has been indexed!"
else
    print_info "products.csv not found, skipping..."
fi

pause_demo

# Step 7: Demonstrate search capabilities
print_step "7" "Search Demonstrations"

print_info "Let's search the indexed data!"
echo ""

# Function to perform search
do_search() {
    local index=$1
    local query=$2
    local description=$3

    echo -e "${BLUE}Searching '$index' for: $description${NC}"
    echo -e "${CYAN}Query: \"$query\"${NC}"

    result=$(curl -s -X GET "http://localhost:9200/$index/_search" \
        -H 'Content-Type: application/json' \
        -d "{\"query\": {\"multi_match\": {\"query\": \"$query\", \"fields\": [\"content\", \"metadata.*\"]}}, \"size\": 2}" 2>/dev/null)

    if command -v jq &> /dev/null; then
        hits=$(echo "$result" | jq '.hits.total.value' 2>/dev/null || echo "0")
        echo -e "${GREEN}Found $hits matching documents${NC}"

        # Show first hit details
        echo "$result" | jq -r '.hits.hits[0]._source |
            if .metadata then
                "  Sample result: " + (.metadata | to_entries | map("\(.key)=\(.value)") | join(", "))
            else
                "  Content preview: " + (.content[0:100] // .content)
            end' 2>/dev/null || true
    else
        # Fallback without jq
        if echo "$result" | grep -q '"hits"'; then
            print_success "Search completed (install jq for detailed results)"
        fi
    fi
    echo ""
}

# Search employee records
if curl -s http://localhost:9200/employee-records > /dev/null 2>&1; then
    do_search "employee-records" "Engineer" "employees who are engineers"
    do_search "employee-records" "San Francisco" "employees in San Francisco"
fi

# Search product catalog
if curl -s http://localhost:9200/product-catalog > /dev/null 2>&1; then
    do_search "product-catalog" "laptop" "laptop products"
    do_search "product-catalog" "kitchen" "kitchen items"
    do_search "product-catalog" "price:199" "products around $199"
fi

pause_demo

# Step 8: Show index statistics
print_step "8" "Index Statistics"

print_info "OpenSearch indices:"
curl -s "http://localhost:9200/_cat/indices?v" | grep -v "^\." || true

echo ""
print_info "Document counts:"
for index in employee-records product-catalog csv-documents; do
    if curl -s http://localhost:9200/$index > /dev/null 2>&1; then
        count=$(curl -s "http://localhost:9200/$index/_count" | jq '.count' 2>/dev/null || echo "N/A")
        print_highlight "$index: $count documents"
    fi
done

pause_demo

# Step 9: Demonstrate bulk operations
print_step "9" "Performance Comparison"

if [ -f "data/products.csv" ]; then
    print_info "Testing bulk vs. individual indexing..."

    # Create test index for performance comparison
    echo ""
    echo -e "${CYAN}Bulk indexing (default):${NC}"
    time ./bin/csv-indexer -csv data/products.csv -index test-bulk -bulk=true 2>&1 | tail -n 3

    echo ""
    echo -e "${CYAN}Individual indexing:${NC}"
    time ./bin/csv-indexer -csv data/sample.csv -index test-individual -bulk=false 2>&1 | tail -n 3

    print_highlight "Bulk indexing is significantly faster for large datasets!"

    # Cleanup test indices
    curl -s -X DELETE http://localhost:9200/test-bulk > /dev/null 2>&1
    curl -s -X DELETE http://localhost:9200/test-individual > /dev/null 2>&1
fi

pause_demo

# Step 10: Access information
print_step "10" "Access Your Data"

echo -e "${BOLD}Your indexed data is now accessible through:${NC}"
echo ""

print_highlight "OpenSearch Dashboards: ${BLUE}http://localhost:5601${NC}"
echo "  → Visual interface for exploring and analyzing your data"
echo "  → Create visualizations and dashboards"
echo "  → Run complex queries with the Dev Tools console"

echo ""
print_highlight "OpenSearch REST API: ${BLUE}http://localhost:9200${NC}"
echo "  → Direct API access for programmatic queries"
echo "  → Integration with other applications"

echo ""
print_highlight "Example API queries you can try:"
echo -e "${CYAN}  # Get all documents from employee-records:${NC}"
echo "  curl 'http://localhost:9200/employee-records/_search?pretty'"

echo -e "${CYAN}  # Search for specific terms:${NC}"
echo "  curl -X POST 'http://localhost:9200/product-catalog/_search?pretty' \\"
echo "    -H 'Content-Type: application/json' \\"
echo "    -d '{\"query\": {\"match\": {\"metadata.category\": \"Electronics\"}}}'"

echo -e "${CYAN}  # Get index statistics:${NC}"
echo "  curl 'http://localhost:9200/_stats?pretty'"

pause_demo

# Cleanup options
print_step "11" "Demo Complete!"

echo -e "${GREEN}${BOLD}Congratulations! You've successfully:${NC}"
echo "  ✓ Set up OpenSearch and Tika services"
echo "  ✓ Processed CSV files into searchable documents"
echo "  ✓ Indexed data with metadata preservation"
echo "  ✓ Performed full-text searches"
echo "  ✓ Explored the data through multiple interfaces"

echo ""
echo -e "${YELLOW}What's next?${NC}"
echo "  • Process your own CSV files: ./bin/csv-indexer -csv your-file.csv"
echo "  • Explore the data in OpenSearch Dashboards"
echo "  • Integrate the indexer into your data pipeline"
echo "  • Customize the XML conversion for your needs"

echo ""
echo -e "${CYAN}Cleanup commands:${NC}"
echo "  • Stop services:     docker-compose down"
echo "  • Remove volumes:    docker-compose down -v"
echo "  • Clean XML files:   rm -rf output/*.xml"
echo "  • Delete indices:    curl -X DELETE http://localhost:9200/*"

echo ""
echo -e "${BOLD}Thank you for trying the CSV to OpenSearch Indexer!${NC}"
echo ""

# Optional: Ask if user wants to keep services running
read -p "Do you want to stop the Docker services now? (y/N): " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Yy]$ ]]; then
    print_info "Stopping Docker services..."
    if command -v docker-compose &> /dev/null; then
        docker-compose down
    else
        docker compose down
    fi
    print_success "Services stopped"
else
    print_info "Services are still running. Use 'docker-compose down' to stop them later."
fi
