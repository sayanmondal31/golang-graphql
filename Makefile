.PHONY: generate run build tidy clean db-up db-down db-shell

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/graphql_app?sslmode=disable
export DATABASE_URL

# Start Postgres in the background (data persists in the pgdata volume)
db-up:
	docker compose up -d

# Stop Postgres (data is kept)
db-down:
	docker compose down

# Open a psql shell inside the container
db-shell:
	docker compose exec postgres psql -U postgres -d graphql_app

# Regenerate gqlgen code after editing graph/schema.graphqls
generate:
	go tool gqlgen generate

# Start the GraphQL server (playground at http://localhost:8080)
run:
	go run ./server.go

# Build a binary into bin/
build:
	go build -o bin/server ./server.go

# Tidy module dependencies
tidy:
	go mod tidy

clean:
	rm -rf bin

sqlc:
	go tool sqlc generate
