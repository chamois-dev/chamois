dev:
  # Dev mode with live reload.
  go tool air

run:
  # Run the server
  go run cmd/chamois/main.go

fmt:
  # Format code
  go tool gofumpt -w -extra .
  go tool gotmplfmt -w ./internal/web/templates

gen:
  # Generate code
  go tool sqlc generate
  cd internal/web/ && bunx @tailwindcss/cli -i assets/css/main.css -o static/index.css -m
