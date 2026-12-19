# Dynamic failover
Goal — measure routing and delivery when a synthetic primary connection fails and returns.
- [x] Pin FRR for the existing disconnected Ubuntu guests.
- [x] Establish both paths, require learned routes and run packet probes through link changes.
- [x] Compare OSPF and eBGP on the reference and candidate backends.
- [x] Record raw measurements and limitations.
Use fixed paths and isolated endpoints so protocol differences are observable. Recovery budgets are synthetic until a customer provides SLOs.

| Coverage | Scenario |
|---|---|
| Unit | Ordered transition evidence |
| Integration | Live FRR in KVM |
| Positive | Primary, secondary, restored path |
| Negative | Reject missing or wrong-protocol routes and prohibit management |
| Stress | Burst probes during convergence |
| Chaos | Inject and remediate primary loss |
| Load | Measure latency and loss in steady phases |
| Mutation | Pinned Go mutation suite |

## Admission before any engine comparison
- [x] Verify matching kernel modules and actual labeled forwarding across both paths.
- [x] Shape each direction to 1,000 and 100 Mbps and reject goodput outside 900–1,100 or 90–110 Mbps respectively.
- [x] Require a passing reference before running candidate trials and reject any candidate that fails either gate.
These thresholds describe synthetic circuits. They do not certify physical line cards or optics.

## Verification

[Method and measurements](method.md) cover one eight-guest matrix. Unit, integration, positive, negative, chaos and short load checks passed. Rate transfers exercised both shaped paths at capacity. Sustained overload and resource exhaustion remain unverified. Go mutation testing killed 80 of 80 generated mutants. Shell scripts and KVM test harness code have no mutation coverage. Keep broader qualification open.

## WAN scope decision

Use an opaque provider service by default. Expand a provider domain only where the scenario needs internal behavior and the input snapshot identifies that behavior. Preserve the same customer endpoints, shared dependencies, circuit identifiers and application checks across both models. A provider serving several sites retains one failure domain across workers. Two circuits alone do not establish physical diversity.

| Evidence and question | Model | Permitted conclusion |
|---|---|---|
| Handoff measurements and a service recovery question | Opaque WAN with directional rates, delay, loss and carrier state | Observed service recovery under the specified impairment |
| Known provider topology, routing policy and label distribution | Explicit MPLS for the relevant paths | Forwarding and convergence for the modeled paths |
| Known VRFs and import and export policy | Add L3VPN to those paths | Isolation and reachability for the tested tenant pairs |
| Internal behavior required but evidence missing | Keep the service boundary and mark the internal check unknown | Synthetic hypotheses only |

Record the input snapshot, selected model per domain, selection reason, evidence source and missing facts before execution. Freeze the selection for replay. Never silently substitute a simpler test for a requested check. Engine qualification still requires both MPLS and bidirectional speed gates regardless of customer visibility.

### Implementation sequence

- [x] Define one immutable service boundary and test default, mixed, contradictory and partial evidence.
- [x] Replay primary loss and restoration at identical handoffs with the same workload and shared dependencies in both modes.
- [ ] Add dynamic LDP on a redundant transit topology. Observe label changes and labeled delivery during failure and restoration.
- [ ] Add two VRFs with overlapping addresses. Verify allowed delivery and continuously probe prohibited cross-tenant paths.
- [ ] Compare boundary observations against a held-out customer incident. Record discrepancies before expanding the model.

The current fixed-label preflight and separate IPv4 failover trial remain independent. Neither proves dynamic MPLS recovery. The synthetic rates of 1 Gbps and 100 Mbps are fixture inputs only.

### WAN replay validation

- [x] Compile immutable per-circuit decisions from a synthetic snapshot. Reject contradictory evidence and block unknown internal claims.
- [x] Use the common Linux reference, shaped paths, sink and carrier trigger to compare opaque, mixed and fixed-label delivery. Require packet counters and deny management.
- [x] Add an opt-in CI target for runners with the pinned KVM guest. Keep offline tests in ordinary CI.

| Category | WAN scenario |
|---|---|
| Unit | Selection reasons and missing evidence |
| Integration | Actual KVM handoffs and sink counters |
| Positive | Both modes and mixed forwarding |
| Negative | Conflicts, unsupported and incomplete evidence, wrong path |
| Stress | Above one million decisions |
| Chaos | Carrier loss and restoration |
| Load | Three bounded 100-packet bursts per guest |
| Mutation | Production Go selectors and evidence checks |
