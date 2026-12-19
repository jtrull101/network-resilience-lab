# Can a site keep operating when its WAN fails?

**Decision requested** — Run a two-worker trial of Containerlab with FRRouting as the first execution backend. Compare it with Mininet and CORE before committing to a platform. Keep the customer model, partitioning and acceptance tests in Go so the same evidence can be collected across engines.

## Start with one customer outcome

A factory loses its primary WAN connection. Local control must continue, telemetry must recover over the approved secondary path, and enterprise clients must remain isolated from controller management. Restoring the link must restore normal routing without a manual restart. A routing table alone cannot tell us whether the factory kept operating.

## Represent the whole network and run the relevant parts

Accept a versioned inventory of devices, policies, links and dependencies from the discovery team. Preserve uncertainty and shared failure domains. If two factories depend on one broker, keep one broker in the model. Giving each site its own healthy copy would hide a correlated outage.

Target a million modeled assets. Start with site boundaries, keep latency-sensitive control loops together and record every relationship crossing workers. Run real software for the active services and routing paths. Represent distant sites through validated boundary behavior. Expand the active region when a substitution changes the outcome. Mark unsupported behavior and missing evidence as unknown. Avoid mandatory per-device licensing.

Provision disposable Linux workers from immutable manifests. Record image versions, inputs, placement and timing. Separate lab traffic from production. Run small regression cases in CI and schedule larger distributed trials on dedicated capacity.

## Choose by evidence

| Candidate | Reason to trial | Risk to measure |
|---|---|---|
| Containerlab with FRRouting | Run routing software and services from versioned images | Provisioning cost and cross-host integration |
| Mininet with Open vSwitch | Evaluate lightweight endpoint populations | Host contention distorting recovery times |
| CORE | Evaluate distributed emulation across Linux workers | Setup complexity and placement overhead |

First compare each engine against a known reference on one host, then repeat across two hosts. Measure application success, local control continuity, isolation and recovery time before, during and after link loss. Repeat with a shared broker outage. Reject a candidate for a material mismatch. Agree timing tolerances from reference measurements before scoring. An unobserved outcome stays unknown.

Among qualifying engines, weight usable capacity 35%, repeatability 25%, CI turnaround 20% and operating cost 20%. Increase active sites until fidelity degrades or a resource budget is reached. Report the last verified size and unresolved gaps. A million modeled assets makes no promise about simultaneous live execution.

## Evidence so far

A disconnected Ubuntu guest delivered a packet over the primary link, then the backup during link loss, then the primary after restoration. This establishes the expected route sequence for the three trials. It leaves convergence time, application continuity and segmentation unverified. Separately, a synthetic million-device model retained all 1,749,993 relationships across four logical workers. Neither result establishes an engine winner.
