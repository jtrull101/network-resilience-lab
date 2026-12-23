# Measuring convergence

Run `make routing` on the local Linux KVM workstation. Use `make routing-reference` for the direct Linux namespace baseline. Both commands check the guest and package digests. The first run downloads the artifacts. No guest has an external uplink.

## Measurement boundaries

Both routers advertise synthetic loopbacks. OSPF uses point-to-point links with costs 10 and 100, one-second hellos and a four-second dead interval. The eBGP trial uses two autonomous systems, inbound weights 200 and 100, a one-second reconnect timer and explicit prefix lists. A carrier change is visible to both ends. These timings do not describe a silent black hole or a lost peer with carrier still up.

Check the exact learned IPv4 prefix, protocol and interface. Require both OSPF adjacencies or both valid eBGP paths before injection and after recovery. The guest observes changes through the Linux routing notification socket. Static fallback routes are absent for the test prefix.

| Recorded value | Interpretation |
|---|---|
| RouteMicros | Monotonic time from requesting a link change to observing the required kernel route, including command and observer overhead |
| ReplyMicros | Time to the first sampled reply observed after that route check |
| LongestGapMicros | Longest interval between observed ICMP replies spanning the link change |
| MissingSequences | Gaps in reply sequence numbers during that interval |

Transition traffic uses stable loopback addresses and a nominal 20 ms interval. A brief interruption can fall between probes. A long restoration time can coexist with uninterrupted delivery on the backup. The steady workload separately requires 100 replies per phase, a maximum RTT below 100 ms and a local prohibition on the management address.

FRR 10.7.1 and libyang 3.13.6 are pinned to the signed FRR Ubuntu Noble package index. Linux namespaces provide the router endpoints on every backend. The same guest binaries enter each namespace. This comparison does not test a vendor appliance, an independent routing stack per candidate, or native distributed controllers.

## Admission gates

The workstation boots Ubuntu Noble from the existing pinned cloud image in a disposable overlay. The Ubuntu snapshot's signed 2026-10-17 metadata fixes the matching 6.8.0-147.147 modules package. Only the MPLS modules enter the guest. The link settings reported by veth are 10,000 Mbps. A token bucket on each end sets the **effective** synthetic circuit rate. FRR Zebra's generic link query reports an unsupported operation, retained in the trial log. Use the observed TCP payload measurements for admission. No physical line speed or automatic cost inference is established.

On each directly connected subnet, a server binds before its peer starts sending. Each direction uses the same connection and runs separately. The sender times 128 MiB for the primary or 16 MiB for the backup through the receiver's final acknowledgement. The primary must deliver 900–1,100 Mbps and the backup 90–110 Mbps in **each** direction. This is a short goodput test. It does not measure simultaneous bidirectional saturation.

For each path, the plant imposes a fixed label, the service router swaps it and a third namespace removes it. The labels are 101 → 201 and 102 → 202. Three test requests per path must reach the sink. Linux traffic-control counters must show three frames at both expected label values. Plain IPv4 requests to the sink prefix are blocked at service ingress. Echo replies use a normal IP return path.

These forwarding and rate checks precede FRR startup. They establish two independent capabilities. They do not prove labeled traffic reconverges during a routing failure. The routing experiment uses ordinary IPv4. Dynamic label distribution, VPN isolation, silent packet loss, hardware buffering and operator-specific timing remain outside this trial.

## Reproducing and reading a run

The host needs bsdtar and GNU tar to extract just the matching MPLS module directory from the verified package. Each ISO contains the selected engine's runtime plus the common trial payload. The first matrix runs both protocols on direct Linux namespaces. A failure stops the second matrix. Each candidate independently repeats every admission check. Keep the complete verbose output, including the guest journal and protocol logs, with the JSON summaries.

A transition starts before the command that changes carrier. Route time includes command execution and the observer's route check. Reply time ends at the first observed ICMP reply after the route check. The maximum inter-reply gap includes normal probe spacing and scheduling. Packets can continue over the backup while the primary reconverges. Treat a restoration time of one second with no missing sequence numbers as a route preference change, with no outage detected at the probe resolution.

Each steady phase requires 100 replies, a maximum RTT below 100 ms and a denied route lookup for the restricted address. This checks policy at three points. It cannot exclude a transient policy violation between checks. The guest deadline is 120 seconds. A timed-out worker yields no usable measurement.

## Single-run observations

Times in milliseconds. Each row represents one independent guest. Gap and missing sequence counts cover the transition to backup. The last column measures the return to primary.

| Backend | Protocol | Backup route | First reply after route | Maximum gap | Missing | Primary restored |
|---|---|---:|---:|---:|---:|---:|
| containerlab | bgp | 69.7 | 83.2 | 83.2 | 3 | 1227.1 |
| core | bgp | 66.7 | 83.4 | 83.5 | 3 | 1227.1 |
| mininet | bgp | 65.8 | 83.7 | 83.7 | 3 | 1227.7 |
| reference | bgp | 65.0 | 83.4 | 83.4 | 3 | 1225.5 |
| containerlab | ospf | 14.2 | 20.6 | 20.6 | 0 | 1016.8 |
| core | ospf | 14.6 | 20.1 | 20.1 | 0 | 1021.0 |
| mininet | ospf | 14.3 | 21.1 | 21.1 | 0 | 1023.2 |
| reference | ospf | 15.3 | 20.4 | 20.5 | 0 | 1018.8 |

All 32 goodput measurements passed. Across the eight guests the primary delivered 935.7–993.9 Mbps forward and 937.2–993.7 reverse. Backup delivered 97.1–100.9 Mbps in each direction. All 16 label checks passed. The 24 steady phases delivered 2,400 of 2,400 probes with a worst RTT of 1.14 ms. No restoration probe gap included a missing sequence number.

The plant initiates eBGP sessions and the service accepts them passively. The resulting observations support using the same acceptance tests across backends. A single observation per combination cannot rank engine performance. The [trial records](results.json) include unrounded rates and transition times. Earlier trials with logging failures or guest timeouts were discarded. All final guests kept the original 120-second limit and concurrency of two.

Containerlab reports that its latest-version lookup failed in the disconnected guest. The runtime comes from a pinned local archive. Zebra's unsupported settings query remains visible. Neither diagnostic is evidence of physical link equivalence. The million-device exercise only builds and counts a synthetic graph. This experiment ran two FRR routers per guest.

## WAN model replay

The synthetic snapshot `synthetic-dual-wan-v1` contains two handoffs with independent model choices. The default uses ordinary IP forwarding at the service boundary. A request for fixed-label forwarding needs topology, policy and label bindings. The selector records the inputs, decision and reason per circuit. Conflicts, missing evidence for a requested internal check, unsupported intent or a blank snapshot block the run. The evidence flags describe a built-in fixture. There is no customer discovery import yet.

| Primary | Backup | Baseline, outage, recovery maximum RTT in ms |
|---|---|---|
| Opaque | Opaque | 0.102, 0.141, 0.128 |
| Fixed labels | Fixed labels | 0.095, 0.253, 0.201 |
| Fixed labels | Opaque | 0.162, 0.086, 0.155 |
| Opaque | Fixed labels | 0.083, 0.095, 0.130 |

The four reference guests in the recorded run used the same sink at `192.0.2.100`. Each passed bidirectional rate and MPLS qualification before the replay. The carrier trigger removes and restores the primary peer. Kernel route preference selects the remaining circuit. Each phase requires a denied management lookup and all 100 ICMP replies with maximum RTT under 100 ms. The opaque handoff counts plain IP packets. A labeled handoff blocks plain IP to the sink and counts both incoming and swapped labels. Label counters include the three preflight requests. The recovery phase adds another 100 packets to the primary counters. Replies use IP.

These observations cover steady delivery on either side of carrier changes. They provide no bound on packet loss during the change. This replay uses static routes and labels. The independent FRR trials measure IPv4 convergence. Neither tests LDP or VRF isolation.

### CI validation

| Target | Environment | Expected evidence |
|---|---|---|
| `make ci` | Linux amd64 with make, curl, tar and access to the pinned downloads and vulnerability database | Quality checks, recorded WAN tests under the race detector, mutation gates and graph benchmark |
| `make wan-ci` | Linux KVM workstation with the pinned image, xorriso, bsdtar, GNU tar, gcc and static libc | All ordinary checks followed by four new disconnected reference guests, two at a time |
| `make wan` | Same KVM prerequisites with the project Go toolchain available | Live WAN suite alone, one PLAN and one RESULT per successful case |

The Quality workflow runs `make ci` on pull requests, main pushes and manual dispatch. Its runner needs the self-hosted and ci-vm labels (the workstation or the NUC). Manual dispatch requires the workflow on the remote default branch. The four files under `reference/testdata/wan` are guest evidence from the first successful matrix, stripped of test-runner indentation and blank lines. The recorded test checks phase order, route, counters, management denial, RTT, rates and labels. It never starts a new VM. The live target uses the host image path and digest in `reference/reference_test.go`. A runner without those resources can validate the recordings only.
