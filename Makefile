.PHONY: check fmt lint security benchmark engines
# Run offline model checks.
check: lint security
	go test -race ./...
# Format Go sources.
fmt:
	gofmt -w *.go reference/*.go
# Verify formatting and static analysis.
lint:
	test -z "$$(gofmt -l *.go reference/*.go)"
	shellcheck reference/user-data reference/prepare reference/provision
	go vet -tags kvm ./...
	golangci-lint run --build-tags kvm
# Scan working files for credentials.
security:
	gitleaks dir .
# Measure graph construction and edge accounting.
benchmark:
	go run .
# Download and verify the pinned guest payload.
.PHONY: prepare reference
prepare:
	bash reference/prepare
# Run a single trial for each engine without connecting the guests to the host.
engines: prepare
	go test -tags kvm -count=1 -run TestEngines -v ./reference
# Exercise the reference twice in fresh guests.
reference:
	go test -tags kvm -count=2 -run TestReference -v ./reference
