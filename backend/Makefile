mg_gen:
	dbmate -u $(DATABASE_URL) -d ./internal/db/migrations new ${name}

mg_up:
	dbmate new --migrations-dir

start_backend:
	go run -C backend cmd/main.go