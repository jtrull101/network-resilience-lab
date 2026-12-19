# Will the factory keep running when its WAN fails?

**Recommendation.** Build a real-time Linux lab with Containerlab for routing and service images, lightweight namespaces for repeated endpoints, and a Go controller that owns placement and pass criteria. Start with one production incident the customer understands. Approve a broader rollout only after reproducing it.

## Define the outcome before building the replica

When a factory loses its primary WAN, local control must continue. Telemetry must resume over an approved path within the customer's recovery budget. Management access must remain restricted throughout failover and restoration. An independent check must confirm that the fault happened. A missed check leaves the result unknown.

## Keep shared dependencies intact

Take a versioned model from the discovery team. Preserve each known link, policy and failure domain, including uncertainty. If two plants share a broker, instantiate it once. Creating a healthy copy at each site would hide a correlated outage.

Partition by site and dependency. Keep control loops together. Run real software on the paths under test and model distant systems at their boundaries. Compare those boundaries with customer observations. Expand the active region where results disagree. Report unsupported behavior and missing evidence alongside verified and failed requirements.

## Choose the execution layer by workload

| Option | Role | Trade-off |
|---|---|---|
| Containerlab | Reproducible routing and service images | Image startup and memory limit density. |
| Mininet | Large populations of simple endpoints | Namespaces share a kernel and require a separate service model. |
| CORE | Alternative when richer emulation is needed | Adopt if its distributed controls justify maintaining another integration. |

Start with open implementations. Require separate evidence for proprietary behavior. Avoid mandatory per-device fees.

## Make each audit reproducible

Run isolated, disposable workers from immutable inputs. Keep lab traffic off customer networks. Run focused regressions in CI and schedule larger trials on dedicated workers. Preserve versions, placement, fault timing, packet observations and application outcomes for replay.

Target a million modeled assets. Size active capacity by the largest trial that still agrees with a trusted reference. Reject material behavioral differences before comparing cost or speed. The first pilot should replay the known failure, verify the correction and turn it into a regression test.
