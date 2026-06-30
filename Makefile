mg_make:
	dbmate new --migrations-dir, -d "./backend/internal/db/migrations" ${name}

start_backend:
	go run -C backend cmd/main.go