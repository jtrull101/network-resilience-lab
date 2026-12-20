.DEFAULT_GOAL := check

# Limit concurrent guests on the workstation.
GUEST_PAIRS := 2
KVM_TEST := go test -parallel $(GUEST_PAIRS) -tags kvm
TRIAL := $(KVM_TEST) -count=1
SCRIPTS := reference/wan reference/mpls reference/routing ci/tools ci/guest-tools \
           reference/user-data reference/prepare reference/provision \
           reference/load reference/remote reference/density

# Quality and model checks
.PHONY: check ci fmt lint security mutation benchmark

check: lint security  ## Run static checks and tests with race detection.
	go test -race ./...

ci:  ## Bootstrap pinned tools and run quality, mutation and graph checks.
	bash ci/tools

fmt:  ## Format Go sources.
	gofmt -w *.go reference/*.go

lint:  ## Check formatting and analyze Go and shell sources.
	test -z "$$(gofmt -l *.go reference/*.go)"
	shellcheck $(SCRIPTS)
	go vet -tags kvm ./...
	golangci-lint run --build-tags kvm

security:  ## Scan for credentials and vulnerable Go dependencies.
	gitleaks dir .
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

mutation:  ## Require full Go mutant coverage and efficacy.
	go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.9.2 unleash \
		--workers 2 --threshold-efficacy 100 --threshold-mcover 100 ./...

benchmark:  ## Measure synthetic graph construction and edge accounting.
	go run .

# Guest preparation
.PHONY: prepare prepare-routing

prepare:  ## Download and verify engine packages.
	bash reference/prepare

prepare-routing: prepare  ## Verify FRR and matching kernel modules.
	bash reference/prepare routing.packages

# Live endpoint trials
.PHONY: reference engines density split containerlab

reference:  ## Run the Linux baseline twice in fresh guests.
	$(KVM_TEST) -count=2 -run TestReference -v ./reference

engines: prepare  ## Exercise each backend with two endpoints.
	$(TRIAL) -run TestEngines -v ./reference

density: prepare  ## Check 10 and 100 endpoints per backend.
	$(TRIAL) -run TestDensity -v ./reference

split: prepare  ## Exercise a dependency across two isolated VMs.
	$(TRIAL) -run TestSplit -v ./reference

containerlab: prepare  ## Run all static Containerlab trials.
	$(TRIAL) -run 'Test(Engines|Split|Density)/containerlab' -v ./reference

# Live routing and WAN trials
.PHONY: routing-reference routing wan wan-ci compare

routing-reference: prepare-routing  ## Qualify both protocols on Linux.
	CGO_ENABLED=0 $(TRIAL) -run 'TestRouting/reference' -v ./reference

routing: routing-reference  ## Compare routing after reference admission.
	CGO_ENABLED=0 $(TRIAL) -run 'TestRouting/(mininet|core|containerlab)' -v ./reference

wan: prepare-routing  ## Replay all WAN model combinations.
	CGO_ENABLED=0 $(TRIAL) -run '^TestWANReplay$$' -v ./reference

wan-ci:  ## Run quality checks and live WAN replay with pinned tools.
	bash ci/tools wan

compare: prepare-routing  ## Run the full live matrix and publish measurements.
	CGO_ENABLED=0 $(TRIAL) -timeout 15m -run '^TestLiveComparison$$' -v ./reference

# Repeated feasibility trials
.PHONY: profile

profile: prepare  ## Measure CPU and peak RSS over three boots per size.
	$(TRIAL) -timeout 45m -run '^TestProfile$$' -v ./reference

.PHONY: telemetry
telemetry: prepare-routing  ## Measure freshness during WAN failover under load.
	CGO_ENABLED=0 $(TRIAL) -run '^TestTelemetry$$' -v ./reference

.PHONY: replay
replay:  ## Compare the fixture or LAB_BASE and LAB_HEAD commit IDs in fresh guests.
	CGO_ENABLED=0 $(TRIAL) -run '^TestReplay$$' -v ./reference

# Documentation
DOCS_UV := .cache/docs-tools/bin/uv
DOCS_RUN := UV_PROJECT_ENVIRONMENT=.cache/docs-env $(DOCS_UV) run --locked zensical

$(DOCS_UV):
	python3 -m venv .cache/docs-tools
	.cache/docs-tools/bin/pip install uv==0.13.7

.PHONY: docs docs-serve
docs: $(DOCS_UV)  ## Build the lab guide and check links.
	$(DOCS_RUN) build --strict

docs-serve: $(DOCS_UV)  ## Preview the guide locally.
	$(DOCS_RUN) serve
