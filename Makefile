.PHONY: check lint test report run migrate generate tools profile benchmark

check: lint test

lint:
	@files=$$("$$(go env GOROOT)/bin/gofmt" -l cmd internal migrations) && \
		test -z "$$files" || { printf 'Formatting check failed:\n%s\n' "$$files"; exit 1; }
	go vet ./...

test:
	go test -race ./...

report:
	mkdir -p reports
	rm -f reports/coverage.out reports/coverage.html
	go test -race -json -coverprofile=reports/coverage.out ./... > reports/test.json || { \
		tail -n 40 reports/test.json; exit 1; }
	go tool cover -html=reports/coverage.out -o reports/coverage.html

run:
	go run ./cmd/app

migrate:
	go run ./cmd/migrate up

tools:
	mkdir -p .bin
	GOBIN="$(CURDIR)/.bin" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
	GOBIN="$(CURDIR)/.bin" go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2

generate: tools
	PATH="$(CURDIR)/.bin:$$PATH" protoc -I . \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		internal/rpc/v1/greetings.proto

profile:
	mkdir -p reports
	go test -run='^$$' -bench='^BenchmarkGreetings$$' -benchtime=3s \
		-outputdir=reports -o reports/greetings.test -cpuprofile=greetings.pprof ./internal/domains/greetings
	go tool pprof -top reports/greetings.pprof

benchmark:
	go test -run='^$$' -bench='^BenchmarkGreetings$$' -benchmem -benchtime=3s -count=5 ./internal/domains/greetings
