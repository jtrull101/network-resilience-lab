# Topology replay

Prove that changing a network definition alone can repair an observed service failure.

- [x] Validate strict JSON, resolve the dependency and analyze single-link failures.
- [x] Build fresh, disconnected Linux guests and exercise the same loaded fault.
- [x] Gate the candidate against fixed expectations and publish comparable evidence.
- [x] Compare Git revisions and validate local gates.

Use Linux namespaces for the first compiler target. Keep controller, broker, fault and budget independent of topology changes. Use deterministic shortest paths in link order. Unsupported scenarios fail closed.

| Coverage | Scenario |
|---|---|
| Unit | Resolve forward and reverse paths |
| Integration | Fresh KVM overlays with real TCP |
| Positive | Restore a healthy service |
| Negative | Invalid graph, partition and unchanged broken candidate |
| Stress | Maximum supported topology and overflow |
| Chaos | Cut and restore a primary link |
| Load | 450 frames at 160 Mbps |
| Mutation | Production Go via Gremlins |

## Reproduce the change

Run `make replay` in a prepared Linux checkout with the [KVM image and guest tools](../routing/method.md). This uses the checked-in [broken fixture](../../networks/factory/baseline.json), [candidate](../../networks/factory/topology.json) and [scenario](../../networks/factory/scenario.json). The fixture must reproduce a missed P95 budget. Both guests must deliver 450 ordered acknowledgements, pass the first and last 50 freshness checks at 100 ms, maintain the local management prohibition at each phase and demonstrate the link state changes. The candidate P95 must meet the scenario limit.

For a Git replay, supply both full commit IDs. The test reads the topology at each commit and rejects any change to the scenario. The candidate may preserve an already healthy service. The initial submission and manual workflow use fixtures when no prior topology exists. Pull requests with a prior topology compare the base with the proposed merge revision. A failing candidate stops the live job.

```fish
env LAB_BASE=340b8bd5d54a9fe69bd47804ba5a6094e91c97e9 LAB_HEAD=240e234fb956c9f6b2b2bed772c8108ac68902ac make replay
```

These are local demonstration commits. After a squash merge use the fixture or a pair of reachable commits.

## Supported model

Replace the JSON definitions in `networks/factory` to try a different network. Declare up to 32 unique node names and 64 uniquely named bidirectional links. Identifiers start with a lowercase ASCII letter and contain up to 31 lowercase letters, digits or hyphens. Each link references two distinct nodes and carries an integer rate of 10–1,000 Mbps per direction. Unknown fields and duplicate keys fail validation.

The scenario selects one source, broker destination, active link to cut and P95 acknowledgement budget of 1–1,000 ms. The Go compiler evaluates loss of every link on the initial shortest path. It logs a zero capacity for disconnection and identifies bottleneck reductions. A selected cut without a usable alternate path blocks live comparison. Only the selected cut is replayed. The Linux guest creates every namespace and veth pair. It programs static routes in both directions and verifies each next hop. Path selection minimizes hops with file order as the tie breaker. Fault timing includes explicit route installation.

The controller sends a 400,000-byte frame every 20 ms. The guest drops the link at frame index 100, restores it at 250 and ends at 450 frames. The local tank model and restricted management address are fixed test controls. Rates are traffic shaper settings. The existing FRR, fixed-label MPLS and calibrated circuit matrix runs separately. This replay does not establish physical throughput, dynamic convergence, customer ACL fidelity, device safety or attack resistance.

## Measured results

| Trial | Baseline P95 | Candidate P95 | Late frames before / after | Decision |
|---|---:|---:|---:|---|
| Working tree fixture | 1,038.22 ms | 0.41 ms | 148 / 0 | Accepted |
| Unchanged broken Git revision | 1,042.52 ms | 1,038.53 ms | 148 / 148 | Rejected |
| [Git change, 100 to 500 Mbps](results.json) | 1,040.24 ms | 0.68 ms | 148 / 0 | Accepted |

One earlier Git run produced no verdict. Both guests exceeded the 120-second deadline during concurrent mutation testing and a guest reported CPU stalls. After bounding graph traversal and running the workloads separately, the Git comparison completed in 70 seconds with the same deadline. This is a single synthetic incident. Validate against independent customer traces before using the model to recommend a production change.

## Independent topology

A second local Git repository supplied [six nodes](relay/topology.json) without changes to the lab. A sensor and collector shared an access link on both paths. The compiler reported the shared link as a single point of failure. Cutting the middle link of the three-hop path moved delivery to the four-hop path. Changing the [relay bottleneck](relay/baseline.json) from 100 to 500 Mbps reduced [observed P95](relay/results.json) from 1,041.43 ms to 1.06 ms and late frames from 150 to zero. To reproduce, use the three JSON definitions in the relay directory in place of the factory definitions in an isolated checkout. The [unchanged factory control](negative.json) records the failed candidate separately.

Production Go mutation passed with 125 mutants killed, none surviving or timed out. The shell and Go test harness still lack mutation coverage. The replay passed in [run 50640408139](https://github.com/jtrull101/network-resilience-lab/actions/runs/50640408139).

The pinned workflow entry point `bash ci/tools replay` ran locally against the same two factory commits. It produced a GitHub step summary with baseline P95 1,041.26 ms and candidate P95 0.40 ms. Existing loaded OSPF trials also passed on Linux, Mininet, CORE and Containerlab after sharing the telemetry transport.
