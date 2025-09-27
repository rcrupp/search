#!/bin/bash

# CSV to OpenSearch Indexer - Setup Script
# =========================================

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Functions
print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

print_info() {
    echo -e "${YELLOW}➜${NC} $1"
}

print_header() {
    echo ""
    echo "========================================="
    echo "$1"
    echo "========================================="
}

# Check prerequisites
check_prerequisites() {
    print_header "Checking Prerequisites"

    # Check for Go
    if command -v go &> /dev/null; then
        GO_VERSION=$(go version | awk '{print $3}')
        print_success "Go is installed: $GO_VERSION"
    else
        print_error "Go is not installed. Please install Go 1.21 or later"
        exit 1
    fi

    # Check for Docker
    if command -v docker &> /dev/null; then
        DOCKER_VERSION=$(docker --version | awk '{print $3}' | sed 's/,$//')
        print_success "Docker is installed: $DOCKER_VERSION"
    else
        print_error "Docker is not installed. Please install Docker"
        exit 1
    fi

    # Check for Docker Compose
    if command -v docker-compose &> /dev/null; then
        COMPOSE_VERSION=$(docker-compose --version | awk '{print $3}' | sed 's/,$//')
        print_success "Docker Compose is installed: $COMPOSE_VERSION"
    elif docker compose version &> /dev/null; then
        COMPOSE_VERSION=$(docker compose version | awk '{print $4}')
        print_success "Docker Compose (plugin) is installed: $COMPOSE_VERSION"
    else
        print_error "Docker Compose is not installed. Please install Docker Compose"
        exit 1
    fi
}

# Download Go dependencies
download_dependencies() {
    print_header "Downloading Go Dependencies"
    print_info "Running go mod download..."
    go mod download
    print_info "Running go mod tidy..."
    go mod tidy
    print_success "Dependencies downloaded successfully"
}

# Build the application
build_application() {
    print_header "Building Application"
    print_info "Creating bin directory..."
    mkdir -p bin
    print_info "Building csv-indexer..."
    go build -o bin/csv-indexer cmd/main.go
    print_success "Application built successfully: bin/csv-indexer"
}

# Start Docker services
start_services() {
    print_header "Starting Docker Services"

    print_info "Starting OpenSearch and Tika containers..."
    if command -v docker-compose &> /dev/null; then
        docker-compose up -d
    else
        docker compose up -d
    fi

    print_info "Waiting for services to be ready (30 seconds)..."
    sleep 5
    echo -n "    "
    for i in {1..25}; do
        echo -n "."
        sleep 1
    done
    echo ""

    # Check OpenSearch
    if curl -s http://localhost:9200 > /dev/null 2>&1; then
        print_success "OpenSearch is running at http://localhost:9200"
    else
        print_error "OpenSearch is not responding. Please check Docker logs"
    fi

    # Check OpenSearch Dashboards
    if curl -s http://localhost:5601/api/status > /dev/null 2>&1; then
        print_success "OpenSearch Dashboards is running at http://localhost:5601"
    else
        print_info "OpenSearch Dashboards is still starting up..."
    fi

    # Check Tika
    if curl -s http://localhost:9998/version > /dev/null 2>&1; then
        print_success "Tika Server is running at http://localhost:9998"
    else
        print_error "Tika Server is not responding. Please check Docker logs"
    fi
}

# Create necessary directories
create_directories() {
    print_header "Creating Project Directories"

    for dir in output data bin; do
        if [ ! -d "$dir" ]; then
            mkdir -p "$dir"
            print_success "Created directory: $dir"
        else
            print_info "Directory already exists: $dir"
        fi
    done
}

# Run sample data
run_sample() {
    print_header "Running Sample Data"

    if [ ! -f "data/sample.csv" ]; then
        print_error "Sample CSV file not found: data/sample.csv"
        return 1
    fi

    print_info "Processing sample CSV file..."
    ./bin/csv-indexer -csv data/sample.csv

    if [ $? -eq 0 ]; then
        print_success "Sample data indexed successfully!"
    else
        print_error "Failed to index sample data"
        return 1
    fi
}

# Display next steps
show_next_steps() {
    print_header "Setup Complete!"

    echo ""
    echo "Your CSV to OpenSearch Indexer is ready to use!"
    echo ""
    echo "Services running:"
    echo "  • OpenSearch:           http://localhost:9200"
    echo "  • OpenSearch Dashboards: http://localhost:5601"
    echo "  • Tika Server:          http://localhost:9998"
    echo ""
    echo "Quick commands:"
    echo "  • Process a CSV file:   ./bin/csv-indexer -csv <your-file.csv>"
    echo "  • View all indices:     curl http://localhost:9200/_cat/indices?v"
    echo "  • Search documents:     curl http://localhost:9200/csv-documents/_search?pretty"
    echo "  • Stop services:        docker-compose down"
    echo ""
    echo "For more options, run: ./bin/csv-indexer -help"
    echo ""
}

# Main execution
main() {
    echo "CSV to OpenSearch Indexer - Setup Script"
    echo "========================================="

    # Parse command line arguments
    SKIP_DOCKER=false
    SKIP_SAMPLE=false

    while [[ $# -gt 0 ]]; do
        case $1 in
            --skip-docker)
                SKIP_DOCKER=true
                shift
                ;;
            --skip-sample)
                SKIP_SAMPLE=true
                shift
                ;;
            --help)
                echo "Usage: ./setup.sh [options]"
                echo ""
                echo "Options:"
                echo "  --skip-docker    Skip starting Docker services"
                echo "  --skip-sample    Skip running sample data"
                echo "  --help          Show this help message"
                exit 0
                ;;
            *)
                echo "Unknown option: $1"
                echo "Run ./setup.sh --help for usage"
                exit 1
                ;;
        esac
    done

    # Run setup steps
    check_prerequisites
    create_directories
    download_dependencies
    build_application

    if [ "$SKIP_DOCKER" = false ]; then
        start_services
    else
        print_info "Skipping Docker services (--skip-docker flag)"
    fi

    if [ "$SKIP_SAMPLE" = false ] && [ "$SKIP_DOCKER" = false ]; then
        run_sample
    else
        print_info "Skipping sample data processing"
    fi

    show_next_steps
}

# Run main function
main "$@"
