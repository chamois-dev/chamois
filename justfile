run:
  # Run the server
  go run cmd/chamois/main.go

fmt:
  # Format code
  go tool gofumpt -w -extra .
  go tool swag fmt cmd/ internal/

gen:
  # Generate code
  go tool sqlc generate
  go tool swag init -g cmd/chamois/main.go --dir . --v3.1 -o ./docs --ot json
