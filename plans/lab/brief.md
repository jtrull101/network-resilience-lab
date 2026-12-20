# Will the plant keep running on its backup link?

Jonathan Trull · Product design proposal

Treat a network change like a software change. Commit the topology, rebuild the affected services in an isolated lab and replay the same incident against both revisions. Start with one known outage and require a measurable improvement before rollout.

## Choose where fidelity matters

Capture nodes, links, rates and shared dependencies in Git. Trace the paths each service needs. Test which link losses disconnect it or reduce capacity. Keep missing dependencies visible.

Compile the affected graph into Linux namespaces, virtual links and real traffic. Use lightweight endpoints for repeated devices and Containerlab when a service needs a distinct image. Keep each simulated control loop local.

Use measured handoff behavior for an opaque provider WAN. Expand to an explicit MPLS path only when topology, routing policy and label bindings support it. If a required fact is missing, mark the internal check unknown.

## Make each failure reproducible

Pin the fault and service budget independently of the proposed fix. Run both revisions in fresh CI guests with no route to the customer. Confirm the fault, traffic delivery, management denial and restoration. Block changes with missing evidence. Retain input hashes and measurements for review.

Report pass, fail or unknown alongside the evidence. Mark real software as emulated, a behavioral model as simulated, and unsupported inputs as assumed. Reserve verified for behavior matched to independent customer observations.

## Can a one-line change restore service?

Two Git commits describe the same four-node factory. Both send 160 Mbps of synthetic telemetry to a broker while a primary link fails for three seconds. Only the standby rate changes, from 100 to 500 Mbps. The acceptance limit is 100 ms at the 95th percentile.

Baseline P95 was 1040.24 ms. Candidate P95 was 0.68 ms. Late readings fell from 148 to 0 of 450. An unchanged 100 Mbps candidate failed the negative control.

All readings arrived in order in both runs. A delivery check alone would have approved the undersized backup. The lab uses static route changes and a simulated controller. Customer equipment timing remains unverified.

## Where to spend the worker budget

| Backend | 10 | 50 | 100 | 150 | CPU (s) | RSS (MiB) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Mininet | 0.11 | 0.40 | 0.72 | 1.06 | 19.1 | 602 |
| CORE | 0.13 | 0.34 | 0.72 | 1.25 | 20.7 | 664 |
| Containerlab | 7.68 | 12.78 | 17.05 | 25.69 | 74.1 | 1586 |

Columns 10–150 show median setup seconds by endpoint count across three boots, excluding boot time. CPU is median process time and RSS the largest peak for a whole VM at 150 endpoints. These separate static tests measure provisioning cost.

Choose Mininet for its low setup cost at 150 endpoints. Keep CORE as an alternative if its services simplify a customer topology. Reserve Containerlab for image isolation. The trials use mnexec, vnoded and Linux containers with a common forwarding stack. They cannot establish vendor equivalence.

## What earns a larger pilot?

The synthetic graph held one million assets and 1,749,993 links. That exercise counted edges. Real-time capacity across workers remains unknown. Partition by failure domain, preserve shared dependencies and measure clock skew before trusting a distributed run.

Replay a recorded outage and its fix against held-out route and service traces. Require the same affected sites, policy outcomes and recovery within agreed tolerances. If they diverge, correct the model before expanding.

[Replay evidence](../topology-replay/plan.md) · [Engine trials](../live-comparison/plan.md)
