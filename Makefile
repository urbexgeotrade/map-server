DB_DSN ?= postgres://postgres:postgres@localhost:5432/urbex?sslmode=disable

migrate-up:
	goose -dir db/migrations postgres "$(DB_DSN)" up

migrate-down:
	goose -dir db/migrations postgres "$(DB_DSN)" down

migrate-status:
	goose -dir db/migrations postgres "$(DB_DSN)" status

migrate-create:
	goose -dir db/migrations create $(name) sql
