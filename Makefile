# Bound concurrent lab runs on the workstation.
GUEST_PAIRS := 2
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
	shellcheck reference/wan reference/mpls reference/routing ci/tools reference/user-data reference/prepare reference/provision reference/load reference/remote reference/density
	go vet -tags kvm ./...
	golangci-lint run --build-tags kvm
# Scan working files for credentials.
security:
	gitleaks dir .
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
# Measure graph construction and edge accounting.
benchmark:
	go run .
# Download and verify the pinned guest payload.
.PHONY: prepare reference
prepare:
	bash reference/prepare
# Run a single trial for each engine without connecting the guests to the host.
engines: prepare
	go test -parallel $(GUEST_PAIRS) -tags kvm -count=1 -run TestEngines -v ./reference
# Exercise the reference twice in fresh guests.
reference:
	go test -parallel $(GUEST_PAIRS) -tags kvm -count=2 -run TestReference -v ./reference
.PHONY: split
# Exercise a dependency across two isolated VMs, with no host network bridge.
split: prepare
	go test -parallel $(GUEST_PAIRS) -tags kvm -count=1 -run TestSplit -v ./reference
.PHONY: mutation
# Exercise all production Go mutants and reject gaps.
mutation:
	go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.9.2 unleash --workers 2 --threshold-efficacy 100 --threshold-mcover 100 ./...
.PHONY: ci
# Bootstrap pinned quality tools inside a disposable runner.
ci:
	bash ci/tools
.PHONY: density
# Check every pair at 10 and 100 resident endpoints before verifying link loss.
density: prepare
	go test -parallel $(GUEST_PAIRS) -tags kvm -count=1 -run TestDensity -v ./reference
.PHONY: containerlab
# Verify the local endpoint image at both densities and across the VM boundary.
containerlab: prepare
	go test -parallel $(GUEST_PAIRS) -tags kvm -count=1 -run 'Test(Engines|Split|Density)/containerlab' -v ./reference
.PHONY: routing routing-reference prepare-routing
# Verify the FRR payload separately so static trials remain offline.
prepare-routing: prepare
	bash reference/prepare routing.packages
# Require real label forwarding and bidirectional throughput before comparing candidates.
routing-reference: prepare-routing
	CGO_ENABLED=0 go test -parallel $(GUEST_PAIRS) -tags kvm -count=1 -run 'TestRouting/reference' -v ./reference
# Run candidate trials only if both reference protocols pass.
routing: routing-reference
	CGO_ENABLED=0 go test -parallel $(GUEST_PAIRS) -tags kvm -count=1 -run 'TestRouting/(mininet|core|containerlab)' -v ./reference

.PHONY: wan wan-ci
# Replay all WAN combinations on the pinned, isolated KVM reference.
wan: prepare-routing
	CGO_ENABLED=0 go test -parallel $(GUEST_PAIRS) -tags kvm -count=1 -run '^TestWANReplay$$' -v ./reference
# Use the pinned CI tools for both offline checks and live WAN trials.
wan-ci:
	bash ci/tools wan
