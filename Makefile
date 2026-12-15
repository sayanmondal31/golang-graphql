.PHONY: generate run build tidy clean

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
