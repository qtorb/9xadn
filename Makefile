.PHONY: build test vet e2e clean

build:
	go build -o bin/aadn ./cmd/aadn
	go build -o bin/aadn-observatory ./cmd/aadn-observatory

test:
	go test ./...

vet:
	go vet ./...

e2e:
	bash scripts/e2e.sh

clean:
	rm -rf bin
