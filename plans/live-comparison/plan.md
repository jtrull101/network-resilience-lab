# Live comparison in CI

Run the three endpoint backends against one disconnected Linux reference in disposable KVM guests. Keep the existing recorded regression tests available independently.

- [x] Group make targets and retain default checks.
- [x] Exercise the reference and require synthetic rates and label forwarding before comparing engines.
- [x] Report setup, guest memory, RTT, transition and forwarding observations, including failed and blocked trials.
- [x] Validate the workflow on the workstation runner.

Unit and negative tests cover the report and missing evidence. Integration and positive tests use three engines. Stress uses 100 endpoints. Chaos and load exercise carrier changes and bounded packet bursts. Run production Go mutation gates. Trial harness mutation remains outside the existing tool's scope.

## Reading the workflow

The Quality workflow runs ordinary checks and a separate live job. The live job uses the existing on-demand Ubuntu workstation VM. It requires nested KVM and installs the guest tools from the runner's signed Ubuntu snapshot. Each trial gets an isolated overlay, two virtual CPUs and 1,536 MiB. The matrix runs two guests at a time with the existing 120-second guest deadline. Run `make compare` locally with the workstation prerequisites in [the routing method](../routing/method.md). The CI-only bootstrap belongs in a disposable VM.

The summary lists the two reference protocols first. Admission requires both to pass. All three backends then run the two protocols and two static density trials each. A failed guest is reported separately from a trial blocked by reference failure. Infrastructure setup failures appear in the prerequisite step. The job log includes the complete guest evidence and per-trial RESULT JSON.

The tests exercise Mininet's mnexec, CORE's vnoded and Containerlab Linux nodes. Linux and FRR provide common forwarding and routing. At 10 and 100 endpoints, every additional pair must pass a reachability check before the focal pair loses its primary link. Setup and memory cover endpoint provisioning and wiring before routing startup. Memory includes guest-wide variation. One measurement per case is a feasibility check, not a ranking or a production capacity estimate.

## First live CI sample

All 14 guests passed in [the workstation job at 34c842c](https://github.com/jtrull101/network-resilience-lab/actions/runs/50524149192/job/155895848317). The job took 9 minutes 16 seconds including bootstrap. Times below exclude VM boot. Failover columns measure time to observe the replacement kernel route. The last column counts missing probes during each switch to backup.

| Backend | Setup at 10 endpoints (s) | Setup at 100 (s) | OSPF (ms) | eBGP (ms) | Missing OSPF / eBGP |
|---|---:|---:|---:|---:|---:|
| Linux reference | — | — | 17.66 | 70.08 | 0 / 3 |
| Mininet | 0.166 | 0.896 | 15.41 | 68.80 | 0 / 3 |
| CORE | 0.142 | 0.782 | 17.21 | 67.60 | 0 / 3 |
| Containerlab | 8.579 | 23.767 | 66.54 | 72.07 | 3 / 3 |

No restoration missed a sequence number. All 32 directional measurements met the rate budgets. Negative memory deltas in several rows mean overall available memory increased during setup. Use repeated runs and process accounting before sizing workers. The isolated guests retain the known virtual link query and offline version lookup diagnostics described in the [routing method](../routing/method.md).
