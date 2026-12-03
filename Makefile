.PHONY: build test vet snapshot demo release-check

build:
	go build -o ore ./cmd/ore

test:
	go test ./...

vet:
	go vet ./...

# Validate the GoReleaser config without publishing anything.
release-check:
	goreleaser check

# Build every release target into dist/ (no tag, no publish).
snapshot:
	goreleaser release --snapshot --clean

# Record docs/demo.gif from docs/demo.tape (requires vhs).
demo: build
	vhs docs/demo.tape
