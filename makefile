.PHONY: build install clean test run

BINARY_NAME=gotemp
INSTALL_PATH=/usr/local/bin

build:
	go build -o ${BINARY_NAME}

install: build
	sudo mv ${BINARY_NAME} ${INSTALL_PATH}/${BINARY_NAME}
	@echo "✓ Installed to ${INSTALL_PATH}/${BINARY_NAME}"

clean:
	go clean
	rm -f ${BINARY_NAME}

test:
	go test -v ./...

run:
	go run .

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o ${BINARY_NAME}-linux-amd64
	GOOS=darwin GOARCH=amd64 go build -o ${BINARY_NAME}-darwin-amd64
	GOOS=darwin GOARCH=arm64 go build -o ${BINARY_NAME}-darwin-arm64
	GOOS=windows GOARCH=amd64 go build -o ${BINARY_NAME}-windows-amd64.exe