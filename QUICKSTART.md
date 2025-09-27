# Quick Start Guide

Get up and running with the CSV to OpenSearch Indexer in under 5 minutes!

## Prerequisites Check (30 seconds)

Ensure you have these installed:
- **Go 1.21+**: `go version`
- **Docker**: `docker --version`
- **Docker Compose**: `docker-compose --version` or `docker compose version`

## Option 1: Automated Setup (2 minutes)

Run the setup script for automatic configuration:

```bash
./setup.sh
```

This will:
- ✅ Check prerequisites
- ✅ Download dependencies
- ✅ Build the application
- ✅ Start Docker services
- ✅ Process sample data
- ✅ Show you how to access your data

## Option 2: Manual Quick Start (3 minutes)

### 1. Start Services (1 minute)
```bash
docker-compose up -d
```

### 2. Build Application (30 seconds)
```bash
go build -o bin/csv-indexer cmd/main.go
```

### 3. Process Sample Data (30 seconds)
```bash
./bin/csv-indexer -csv data/sample.csv
```

### 4. Verify Success (30 seconds)
```bash
# Check indexed documents
curl http://localhost:9200/csv-documents/_count

# View sample data
curl http://localhost:9200/csv-documents/_search?pretty | head -20
```

## Option 3: Using Make (2 minutes)

```bash
# One command to rule them all
make full-run
```

Or step by step:
```bash
make docker-up    # Start services
make build        # Build application
make run          # Process sample data
```

## Accessing Your Data

### Web Interface
Open **OpenSearch Dashboards**: http://localhost:5601
- No login required (security disabled for local development)
- Navigate to "Discover" to explore your data
- Use "Dev Tools" for advanced queries

### API Access
```bash
# Search for specific terms
curl -X POST http://localhost:9200/csv-documents/_search \
  -H 'Content-Type: application/json' \
  -d '{"query": {"match": {"content": "engineer"}}}'

# Get all documents
curl http://localhost:9200/csv-documents/_search?pretty
```

## Process Your Own CSV

```bash
./bin/csv-indexer -csv path/to/your/file.csv -index my-index-name
```

### Command Options
- `-csv`: Path to your CSV file (required)
- `-index`: Custom index name (default: "csv-documents")
- `-skip-tika`: Skip Tika parsing for faster processing
- `-bulk`: Use bulk indexing (default: true)

## Common Tasks

### Search Documents
```bash
# Using Make
make search

# Using curl
curl "http://localhost:9200/csv-documents/_search?q=keyword"
```

### List All Indices
```bash
make list-indices
# or
curl http://localhost:9200/_cat/indices?v
```

### Process Multiple Files
```bash
for file in data/*.csv; do
  ./bin/csv-indexer -csv "$file" -index "$(basename "$file" .csv)"
done
```

### Delete an Index
```bash
curl -X DELETE http://localhost:9200/csv-documents
```

## Troubleshooting

### Services Won't Start
```bash
# Check if ports are in use
netstat -an | grep -E "9200|9998|5601"

# View Docker logs
docker-compose logs
```

### Tika Connection Failed
```bash
# Check if Tika is running
curl http://localhost:9998/version

# Process without Tika
./bin/csv-indexer -csv data/sample.csv -skip-tika
```

### Out of Memory
Edit `docker-compose.yml` and increase memory:
```yaml
environment:
  - "OPENSEARCH_JAVA_OPTS=-Xms1g -Xmx1g"
```

Then restart:
```bash
docker-compose down
docker-compose up -d
```

## Stop Services

```bash
# Stop containers
docker-compose down

# Stop and remove all data
docker-compose down -v
```

## Next Steps

1. 📊 **Explore the Demo**: Run `./demo.sh` for an interactive demonstration
2. 📚 **Read the Documentation**: See `README.md` for detailed information
3. 🔧 **Customize Configuration**: Copy `config.yaml.example` to `config.yaml`
4. 📈 **Create Visualizations**: Use OpenSearch Dashboards to build charts
5. 🔄 **Automate Your Workflow**: Integrate into your data pipeline

## Quick Commands Reference

| Task | Command |
|------|---------|
| Start services | `docker-compose up -d` |
| Build app | `go build -o bin/csv-indexer cmd/main.go` |
| Process CSV | `./bin/csv-indexer -csv file.csv` |
| View indices | `curl http://localhost:9200/_cat/indices?v` |
| Search data | `curl http://localhost:9200/index/_search?pretty` |
| Stop services | `docker-compose down` |
| Clean everything | `docker-compose down -v && rm -rf output/` |

## Need Help?

- Check the full README: `README.md`
- Run with help flag: `./bin/csv-indexer -help`
- View Make commands: `make help`
- Check service logs: `docker-compose logs`

---

**Ready to process your data? Start with your own CSV file:**
```bash
./bin/csv-indexer -csv your-data.csv -index your-index
```

Happy indexing! 🚀