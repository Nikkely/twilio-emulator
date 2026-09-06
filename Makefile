BINARY := twilio-emulator
MODULE := github.com/Nikkely/twilio-emulator

.PHONY: build build-darwin-arm64 build-darwin-amd64 test clean

build:
	go build -o $(BINARY) .

build-darwin-arm64:
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -o $(BINARY)-darwin-arm64 .

build-darwin-amd64:
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 go build -o $(BINARY)-darwin-amd64 .

test:
	go test -v -race ./...

clean:
	rm -f $(BINARY) $(BINARY)-darwin-arm64 $(BINARY)-darwin-amd64
