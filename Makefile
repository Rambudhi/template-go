ARCH = amd64
CGO_ENABLED = 0
OS = linux

# Version control information
GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GIT_BRANCH ?= $(shell git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")

# Linker flags to inject version information
LDFLAGS = -X main.VersionCommit=${GIT_COMMIT} \
          -X main.VersionBranch=${GIT_BRANCH}

all: build

test:
	go test -short -count 1 -race  ./...

build: clean tidy
	# go mod download
	CGO_ENABLED=${CGO_ENABLED} GOOS=${OS} GOARCH=${ARCH} go build -ldflags "${LDFLAGS}" -o bin/app .

build-local: tidy
	go build -ldflags "${LDFLAGS}" -o bin/app.local .

tidy:
	go mod tidy

clean:
	if [ -f bin/app ] ; then rm bin/app ; fi

clean-local:
	if [ -f bin/app.local ] ; then rm bin/app.local ; fi

run:
	go run .

.PHONY: all test build build-local clean clean-local run tidy
