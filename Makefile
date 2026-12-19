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
	shellcheck reference/user-data
	go vet -tags kvm ./...
	golangci-lint run --build-tags kvm
# Scan working files for credentials.
security:
	gitleaks dir .
# Measure graph construction and edge accounting.
benchmark:
	go run .
# Check local executable availability before attempting live trials.
engines:
	@failed=0; for tool in containerlab mn core-daemon; do command -v $$tool || { echo "Missing $$tool"; failed=1; }; done; exit $$failed
.PHONY: reference
# Run a disconnected Linux failover trial on a KVM host.
reference:
	shellcheck reference/user-data
	go test -tags kvm -count=2 -v ./reference
