BINARY=txmonitor
BUILD_DIR=./bin

build:
	go build -o $(BUILD_DIR)/$(BINARY) ./main.go

# Build for all platforms
build-all:
	GOOS=linux   GOARCH=amd64  go build -o $(BUILD_DIR)/$(BINARY)-linux-amd64   ./main.go
	GOOS=darwin  GOARCH=arm64  go build -o $(BUILD_DIR)/$(BINARY)-darwin-arm64  ./main.go
	GOOS=windows GOARCH=amd64  go build -o $(BUILD_DIR)/$(BINARY)-windows.exe   ./main.go

run:
	go run ./main.go watch 0xYourAddressHere --network cronos

test:
	go test ./...

tidy:
	go mod tidy

clean:
	rm -rf $(BUILD_DIR)
