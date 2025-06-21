run:
	air

run-mobile:
	ERUDA=true air

lint:
	golangci-lint run --fix

lintsql:
	sqlfluff lint --dialect sqlite service/datalayer/***

test:
	go test ./...

cover:
	mkdir -p .tmp
	go test -coverprofile .tmp/cover.out -covermode atomic -coverpkg ./.,./handler/...,./service/...,./tests/... ./tests -v -shuffle on
	go tool cover -html=./.tmp/cover.out -o ./.tmp/cover.html
	go run ./cmd/fileserve/ -file ./.tmp/cover.html

serve-cover:
	go tool cover -html=./.tmp/cover.out -o ./.tmp/cover.html
	go run ./cmd/fileserve/ -file ./.tmp/cover.html

generate:
	sql-migrate up
	sqlc generate
