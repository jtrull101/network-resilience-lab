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
