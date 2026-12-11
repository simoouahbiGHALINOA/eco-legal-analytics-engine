# Deployment

## Build

```powershell
go build ./...
go test ./...
```

## Run

```powershell
go run ./cmd/server
```

## Container

```powershell
docker build -t eco-legal-analytics-engine:local .
docker run --rm -p 8080:8080 --env-file .env.example eco-legal-analytics-engine:local
```

Use a secret manager for `ECO_API_KEY`. Configure persistent storage at
`ECO_DATA_DIR` for repositories that persist state.
