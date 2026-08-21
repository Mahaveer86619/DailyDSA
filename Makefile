.PHONY: build run seed seed-reset test vet fmt tidy clean

build:
	go build -o dailydsa ./cmd/dailydsa

run: build
	./dailydsa

# Seed the local SQLite DB (data/dailydsa.db) from notes/DailyDSA/data/.
# Idempotent: safe to re-run whenever the notes/ cache is refreshed.
seed:
	go run ./cmd/seed

seed-reset:
	go run ./cmd/seed -reset

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

tidy:
	go mod tidy

clean:
	rm -f dailydsa dailydsa.exe
