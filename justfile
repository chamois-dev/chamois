run:
  # Run the server
  go run cmd/chamois/main.go

fmt:
  # Format code
  go tool gofumpt -w -extra .

gen:
  # Generate code
  go tool sqlc generate
