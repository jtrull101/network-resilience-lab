# Will the plant keep running on its backup link?

Jonathan Trull · Product design proposal

Start with one customer incident. Model the full estate as a dependency graph, then run the affected paths and services in an isolated Linux lab. Approve expansion only when the lab reproduces the incident and its fix.

## Choose where fidelity matters

Keep every known asset, policy and shared dependency in a versioned snapshot. If two sites use one broker, model it once. Preserve uncertain links and unknown failure domains.

Use Go to place each control loop on one worker. Place routers and services that need distinct software images in Containerlab. Use Mininet namespaces for repeated endpoints. Both use the Linux kernel, which limits device fidelity.

Use measured handoff behavior for an opaque provider WAN. Expand to an explicit MPLS path only when topology, routing policy and label bindings support it. If a required fact is missing, mark the internal check unknown.

## Make each failure reproducible

Run approved outage and security scenarios in disposable CI workers with no route to the customer. Record the snapshot, software digests, event times and packet evidence. Verify that the fault occurred, check the allowed and prohibited paths, then restore the link. A missing observation leaves the verdict unknown.

Report pass, fail or unknown alongside the evidence. Mark real software as emulated, a behavioral model as simulated, and unsupported inputs as assumed. Reserve verified for behavior matched to independent customer observations.

## A route can recover before service does

We offered 160 Mbps of synthetic plant telemetry for nine seconds. After two seconds we cut the 1 Gbps primary for about three seconds. The 100 Mbps backup could carry traffic, but the broker could no longer acknowledge every reading within 100 ms.

In one Linux reference run, the backup route appeared after 14.2 ms. 203 of 450 acknowledgements were late. The backlog at restoration cleared 1105 ms after the command to restore the primary.

The simulated controller kept advancing locally. All readings arrived in order and the last 50 met the deadline. A reachability check alone would have missed the stale data. Set separate budgets for local control, telemetry freshness and recovery with the customer.

## Where to spend the worker budget

| Backend | 10 | 50 | 100 | 150 | CPU (s) | RSS (MiB) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Mininet | 0.11 | 0.40 | 0.72 | 1.06 | 19.1 | 602 |
| CORE | 0.13 | 0.34 | 0.72 | 1.25 | 20.7 | 664 |
| Containerlab | 7.68 | 12.78 | 17.05 | 25.69 | 74.1 | 1586 |

Columns 10–150 show median setup seconds by endpoint count, excluding boot. CPU is median process time and RSS is the largest peak for the whole VM at 150 endpoints. Each cell covers three local boots with static routes. Mininet initially missed the separate WAN rate gate. All four paths passed after scaling burst capacity with link speed.

Choose Mininet for its low setup cost at 150 endpoints. Keep CORE as an alternative if its services simplify a customer topology. Reserve Containerlab for image isolation. The trials use mnexec, vnoded and Linux containers with a common forwarding stack. They cannot establish vendor equivalence.

## What earns a larger pilot?

The synthetic graph held one million assets and 1,749,993 links. That exercise counted edges. Real-time capacity across workers remains unknown. Partition by failure domain, preserve shared dependencies and measure clock skew before trusting a distributed run.

Replay a recorded outage and its fix against held-out route and service traces. Require the same affected sites, policy outcomes and recovery within agreed tolerances. If they diverge, correct the model before expanding.

[Trial method and CI evidence](../live-comparison/plan.md) · [Density samples](../live-comparison/profile.json) · [Delivery samples](../live-comparison/telemetry.json)
