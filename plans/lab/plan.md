# Compare real-time emulation
Goal — preserve shared dependencies across workers and validate failover.
- [x] Generate synthetic sites and partition by site to preserve locality.
- [x] Check edge conservation and benchmark one million modeled devices.
- [x] Verify real packets before, during and after a primary link outage inside disposable KVM.
- [x] Compare Containerlab, Mininet and CORE on isolated Linux hosts.
- [x] Validate recovery and segmentation before ranking.
Use local KVM for the baseline. Cross-VM trials need a dedicated private link because CI guests are isolated.
Unit and positive tests cover placement. Negative tests cover invalid size.
Stress exercises a million nodes. Integration requires real engines.
Chaos covers WAN loss. Load measures periodic ICMP latency and loss in each phase.
Mutation must detect dropped dependencies.

One local run of `make benchmark` built 1,000,000 synthetic nodes and counted 1,749,993 edges in 11,528 microseconds. Four logical workers had 749,997 cross-worker edges. No packets or actual workers were involved.

## Live reference
Run `make reference` on the Linux workstation with KVM access. It boots the checksum-verified Ubuntu cloud image twice using temporary overlays. The guest has a one-port virtual hub with no uplink. The two paths are veth pairs inside the guest. The runner waits for carrier notifications before checking the selected static route and 100 ICMP exchanges per phase. Timing measures neither convergence nor sustained availability.

Keep the two CI job slots separate from the number of logical partitions. No runner registration, shared-network change or host package installation is required for this reference. The engine packages in `reference/packages` are cached by `make prepare` and deployed only inside the offline guests.

## Engine comparison
- [x] Pin engine artifacts for the Ubuntu guest without changing the host.
- [x] Run identical static routes, link outage, restoration and isolation checks.
- [x] Capture engine-specific timings and report missing evidence.
- [x] Exercise cross-worker dependencies separately from single-guest trials.
Use an offline payload disk for repeatability. Limit the first comparison to defensive tests on synthetic endpoints.

### Partition trial
- [x] Move the telemetry destination behind the service router to a second disposable VM.
- [x] Compare loss and maximum round-trip time for 100 periodic synthetic probes per phase.
- [x] Verify the restricted destination by requiring the explicit policy rejection.
The initial lab budget is zero lost probes and under 100 ms maximum RTT in each steady phase. This synthetic budget is independent of customer SLOs. Use an inherited Unix socket pair to avoid external interfaces.

### Density trial
- [x] Provision 10 and 100 endpoints as independent pairs on the same guest budget.
- [x] Require one successful round trip per pair and rerun failover under residency.
- [x] Record available guest memory and setup time, keeping topology complexity separate.

### Synthetic process
- [x] Exercise one local tank controller with a disconnected telemetry destination.
- [x] Verify continued local control, ordered replay and empty backlog on recovery.
Keep the simulation discrete and deterministic. It checks application semantics independently of real-time packet delivery and makes no claim of vendor equivalence.

## Result

The 15 guest trials and five model sizes passed. See [measurements](results.json), [limitations](evidence.md) and [one-page proposal](Network-Resilience.pdf). The CI command passed locally. The repository has no remote and the KVM suite runs on the workstation outside CI.

The next decision is which historical incident and recovery budget to use for calibration. Vendor fidelity, multi-host execution and sustained application traffic remain unverified.
