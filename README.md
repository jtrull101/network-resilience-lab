# Network resilience lab

All 450 readings reached the broker. The controller waited over 100 ms for 148 of the replies. A reachability test would have passed.

This lab replays the same outage before and after a network change. In the [factory example](networks/factory), the only change is a faster backup link. Both runs send 160 Mbps of telemetry and lose the primary for three seconds.

## Run it

With Go 1.27.5 and Make, run `make benchmark` to build the synthetic graph and count links across workers. This runs without VMs.

For the live test, [prepare a Linux host with KVM](docs/index.md), then run `make replay`. It boots two disposable guests and prints a comparison.

| [Recorded local run](plans/topology-replay/results.json) | Backup | P95 acknowledgement time | Over 100 ms |
|---|---:|---:|---:|
| Original | 100 Mbps | 1,040 ms | 148 of 450 |
| Proposed | 500 Mbps | 0.68 ms | 0 of 450 |

In this example the original should miss the [100 ms target](networks/factory/scenario.json). The command passes when the candidate meets it and both guests complete the fault and recovery checks. Your timings will vary.

The four-node replay uses static routes. [OSPF and BGP trials](plans/routing/method.md) and [engine benchmarks](plans/live-comparison/plan.md) run separately.

[Design brief](plans/lab/Network-Resilience.pdf) · [Backlog](features.json)
