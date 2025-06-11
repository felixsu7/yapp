run:
	go tool air

run-mobile:
	ERUDA=true go tool air

lint:
	golangci-lint run --fix

lintsql:
	sqlfluff fix --dialect sqlite migrations/

test:
	mkdir -p .tmp
	go test -coverprofile .tmp/cover.out -covermode atomic -coverpkg ./.,./handler/...,./store/...,./tests/... ./tests -v -shuffle on

cover: test
	go tool cover -html=./.tmp/cover.out -o ./.tmp/cover.html
	go run ./cmd/fileserve/ -file ./.tmp/cover.html

serve-cover:
	go tool cover -html=./.tmp/cover.out -o ./.tmp/cover.html
	go run ./cmd/fileserve/ -file ./.tmp/cover.html

generate:
	go tool sql-migrate up
	SQLITE_DSN=test.db go tool bobgen-sqlite
