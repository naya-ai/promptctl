.PHONY: build test vet install clean demo-gif social-gif

build:
	go build -o bin/promptctl ./cmd/promptctl/

test:
	go test -race ./...

vet:
	go vet ./...

install:
	go install ./cmd/promptctl/

demo-gif: build
	python3 scripts/generate-demo-gif.py

social-gif:
	python3 scripts/generate-social-gif.py

clean:
	rm -rf bin/
