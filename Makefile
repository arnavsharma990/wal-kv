.PHONY: test race vet

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...
