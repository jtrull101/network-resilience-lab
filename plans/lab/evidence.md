# Technical appendix — local Linux trials

## Local measurements

| Endpoint implementation | Setup, 10 | Setup, 100 | Peak RTT, 100 | Peak RTT, split |
|---|---:|---:|---:|---:|
| Mininet mnexec | 0.14 s | 0.73 s | 0.670 ms | 6.307 ms |
| CORE vnoded | 0.12 s | 0.90 s | 1.912 ms | 3.649 ms |
| Containerlab Linux | 9.32 s | 23.90 s | 0.725 ms | 2.169 ms |

All three passed the primary, outage and restored phases at 2, 10 and 100 endpoints and with the destination in a second VM. The reference peaked at 1.094 ms in the split trial. Each split trial had two local endpoints and one external guest on the same physical workstation. Each phase delivered 100 of 100 probes and returned the expected policy denial.

The 100-endpoint runs reduced guest available memory by about 5 MiB for mnexec, 41 MiB for vnoded and 604 MiB for Containerlab. At 10 endpoints, available memory increased slightly during one run. Cache movement makes small deltas noisy. Treat these as observations from one machine.

The model trial counted 1,749,993 edges across 1,000,000 logical nodes. 749,997 edges crossed logical worker boundaries. The 14.35 ms elapsed time includes allocation, placement and edge counting for this regular graph. No engine instantiated those nodes.

## What the results mean

The smallest useful comparison asks whether the same path and policy assertions survive a change in execution engine or placement. The setup cost reflects each integration as implemented, including launching Docker for Containerlab. A namespace creation tool does less work than a container orchestrator. These measurements describe this harness only.

| Candidate | Actual code exercised | Work still required before selecting it |
|---|---|---|
| Mininet 2.3.0 | Static build of `mnexec` creates private namespaces. Linux retains each namespace after its helper exits. | Compare the full Mininet API and Open vSwitch under control-plane churn. |
| CORE 9.2.1 | `vnoded` creates a persistent node per endpoint. The lab attaches the namespace by process ID. | Test CORE session management and native distributed scheduling against application requirements. |
| Containerlab 0.83.0 | The CLI runs a declared topology with Linux nodes and links on Docker 29.10.1. The local endpoint image is built from the verified Ubuntu guest. | Replace the minimal endpoint with a real routing image for convergence tests. |

Use namespaces for endpoint density and Containerlab where image fidelity matters. Keep CORE in consideration if its session management reduces the cost of multi-site tests. The current tests do not measure that benefit.

## How to reproduce

From the PoC worktree on the Linux workstation, run these targets. The guest image path and digest match the workstation Ansible role at `908dfef`. QEMU needs access to KVM. Host prerequisites include xorriso, a static C compiler and the pinned Go version. Run the KVM targets on the host. The isolated CI runners have no assumed nested virtualization.

| Target | Evidence |
|---|---|
| `make ci` | Bootstraps checksummed tools in a temporary directory, runs checks, mutation tests and graph benchmarks. |
| `make reference` | Repeats the direct Linux namespace reference in two fresh guests. |
| `make engines` | Runs the two-endpoint scenario on each candidate. |
| `make density` | Validates every additional pair at 10 and 100 endpoints before exercising failover on the focal pair. |
| `make split` | Places the allowed destination behind the service router on a second Linux VM. Only a private socket connects the VMs. |

Each guest has two virtual CPUs and 1,536 MiB RAM. Each client trial has a 120-second deadline including boot, payload preparation and shutdown. Split trials also have a 240-second outer deadline for both guest lifecycles. The guest uses a temporary disk overlay. The reference and candidates use the same Linux kernel networking behavior. No customer traffic, host bridge or production route is used.

## Interpretation limits

- Setup starts in the booted guest before provisioning and ends when every link has been configured. It excludes boot, validation and teardown. The available-memory snapshots include guest services and cache effects. They cannot establish process memory usage.
- Each phase requires the expected route, 100 replies at a nominal 20 ms interval, maximum round-trip time below 100 ms and an explicit prohibited-route rejection. These are synthetic budgets. Samples start after the link event. No bound on the interruption during transition follows from them.
- The restricted address exists on the service namespace. A source-side prohibition verifies a local policy. End-to-end firewall enforcement, vendor software and application continuity remain open.
- The 100 endpoints form 50 separate pairs. Only one pair experiences the outage. A million-node graph is a separate in-memory test of placement and dependency retention. No throughput or cost extrapolation is justified.
- The shared broker and site dependencies in the graph are synthetic. The tank test exercises local control and telemetry replay independently of the guests. A future customer trial needs a calibrated service model and an observed incident.

## Decision rule

Reject a material mismatch against the customer reference first. For candidates that pass, compare usable capacity (35%), repeatability (25%), CI turnaround (20%) and operating cost (20%). One successful sample per configuration does not establish a distribution or a cost curve. Keep the score open until repeated representative trials support it.
