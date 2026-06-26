include backend/.env
export

db-up:        ; docker compose up -d
db-reset:     ; docker compose down -v && docker compose up -d
migrate:      ; goose -dir backend/migrations postgres "$(DATABASE_URL)" up
migrate-down:      ; goose -dir backend/migrations postgres "$(DATABASE_URL)" down
migrate-status:      ; goose -dir backend/migrations postgres "$(DATABASE_URL)" status
sqlc:         ; cd backend && sqlc generate
seed:         ; cd backend && go run ./cmd/seed
api:          ; cd backend && go run ./cmd/api
fresh:        ; $(MAKE) db-reset && sleep 3 && $(MAKE) migrate && $(MAKE) seed
