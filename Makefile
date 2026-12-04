.PHONY: migrate-up migrate-down seed test
migrate-up:
	go run ./cmd/migrate-local
migrate-down:
	@echo "Automatic rollback disabled. Use a reviewed migration on the local ERP database."
	@exit 1
seed:
	@echo "Legacy seeds are excluded. Use synthetic development fixtures."
	@exit 1
test:
	go test ./...
