mg_gen:
	dbmate -u $(DATABASE_URL) -d ./internal/db/migrations new ${name}

mg_up:
	dbmate -u $(DATABASE_URL) -d ./internal/db/migrations up

mg_down:
	dbmate -u $(DATABASE_URL) -d ./internal/db/migrations down

start_backend:
	go run -C backend cmd/main.go