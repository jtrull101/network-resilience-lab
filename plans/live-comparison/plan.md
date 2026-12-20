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

## Final evaluation

- [x] Profile 10, 50, 100 and 150 endpoints, three independent guest boots per engine and size. Capture host CPU seconds and peak resident memory per QEMU process.
- [x] Send ordered telemetry at a synthetic 160 Mbps demand through the shaped WAN. Check delivery, deadline misses, local control, backlog and drain after restoration.
- [x] Prepare a two-page decision brief and retain raw samples separately.

Use nearest-rank P50/P95. With three repetitions P95 is the observed maximum. Count all failures. Unit and negative checks cover quantiles and queue integrity, integration and positive coverage use real guests, stress covers the largest cohort, chaos and load cover failover under demand. Retain the Go mutation and CI gates.

### Local density measurements

All 36 fresh KVM guests passed in 1,190 seconds with two concurrent jobs. Each guest had two vCPUs and 1,536 MiB RAM. The [raw samples](profile.json) include host QEMU user plus system CPU time and Linux peak resident memory for the entire guest process, including boot and virtualization overhead. These numbers cannot size individual endpoints. Setup covers wiring and provisioning. The sampled run preceded the addition of automatic percentile logging to the harness. The table uses the same nearest-rank calculation on the trial records.

| Backend | Endpoints | Setup P50 / P95 (s) | CPU P50 / P95 (s) | Peak RSS P50 / P95 (MiB) |
|---|---:|---:|---:|---:|
| mininet | 10 | 0.11 / 0.16 | 18.54 / 23.42 | 564.26 / 581.56 |
| core | 10 | 0.13 / 0.13 | 16.79 / 16.85 | 556.26 / 561.34 |
| containerlab | 10 | 7.68 / 17.05 | 26.90 / 31.79 | 1135.42 / 1154.28 |
| mininet | 50 | 0.40 / 0.49 | 18.35 / 19.28 | 563.28 / 595.59 |
| core | 50 | 0.34 / 0.39 | 17.06 / 18.03 | 563.77 / 564.12 |
| containerlab | 50 | 12.78 / 13.62 | 39.16 / 40.26 | 1323.39 / 1329.42 |
| mininet | 100 | 0.72 / 0.73 | 17.77 / 17.87 | 567.19 / 604.03 |
| core | 100 | 0.72 / 0.75 | 17.50 / 17.84 | 595.97 / 596.02 |
| containerlab | 100 | 17.05 / 17.13 | 51.99 / 52.83 | 1550.65 / 1556.30 |
| mininet | 150 | 1.06 / 1.13 | 19.14 / 23.99 | 592.72 / 601.58 |
| core | 150 | 1.25 / 1.37 | 20.67 / 21.33 | 628.13 / 663.84 |
| containerlab | 150 | 25.69 / 27.65 | 74.07 / 74.92 | 1585.16 / 1586.41 |

### Loaded OSPF failover

[Initial trial](initial-telemetry.json) — three guests passed. Mininet's primary delivered 852.77 and 857.67 Mbps, below the 900 Mbps floor. Its telemetry test never started. The fixed 256 KiB token bucket represented about 2 ms at 1 Gbps and 21 ms at 100 Mbps. TestBurstWindow reproduced that configuration mismatch. The revised trial gives each direction 20 ms of tokens at its configured rate. The ±10% admission gate and 50 ms queue latency setting are unchanged. A single comparison cannot isolate the cause of the original rate shortfall.

Each admitted guest first runs the unloaded failover. A separate local producer then advances a simulated tank every 20 ms and offers a 400,000-byte frame per reading over TCP. The broker replays the model and acknowledges each frame in sequence. The 100 ms freshness budget is synthetic. The backlog includes unacknowledged readings at the restoration command. Drain time ends when the last of those readings is acknowledged. Service can still be stale while newer messages catch up. The local control timing records scheduling delay and cannot establish hardware safety.

[Revised trial](telemetry.json) — all four guests passed admission, fixed-label MPLS forwarding, OSPF transitions, policy checks and the expected overload and recovery assertions. Each completed all 450 acknowledgements with no deadline misses among the first or last 50. Each row is one run.

| Guest | Backup route (ms) | Late | Pending at restore | Drain (ms) | ACK P95 (ms) | Max local delay (ms) |
|---|---:|---:|---:|---:|---:|---:|
| containerlab | 67.91 | 226 | 150 | 1382.98 | 3239.54 | 1.11 |
| core | 65.80 | 211 | 67 | 1123.41 | 1567.41 | 4.12 |
| mininet | 14.17 | 203 | 61 | 1106.86 | 1446.49 | 2.00 |
| reference | 14.22 | 203 | 61 | 1104.60 | 1444.19 | 1.26 |

### Final local comparison

[All 14 guests](comparison.json) passed in 509 seconds with the revised shaper. All 32 directional rate measurements met the ±10% budgets. Four OSPF guests also completed the loaded application scenario. This local run is separate from the earlier GitHub Actions sample. The [decision brief](../lab/Network-Resilience.pdf) uses the standalone density and revised telemetry runs above.

Unit, positive and negative checks passed with race detection. KVM integration, density stress through 150 endpoints, link failure and restoration under load passed. The production Go mutation gate passed. Mutation testing of shell scripts and the test harness remains incomplete.

### Offline guest shutdown

Run 50624051084 recorded the CORE OSPF results but exceeded the guest budget during shutdown with systemd-timesyncd still stopping.

- [x] Reproduce the missing service stop and verify failure propagation.
- [x] Stop network time synchronization before provisioning the isolated guest.
- [x] Validate real guest shutdown twice with the unchanged 120-second budget.
- [x] All 14 trials passed in [run 50640408139](https://github.com/jtrull101/network-resilience-lab/actions/runs/50640408139). CORE OSPF completed in 78.39 seconds.
