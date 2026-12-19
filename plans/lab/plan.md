# Compare real-time emulation
Goal — preserve shared dependencies across workers and validate failover.
- [x] Generate synthetic sites and partition by site to preserve locality.
- [x] Check edge conservation and benchmark one million modeled devices.
- [x] Verify real packets before, during and after a primary link outage inside disposable KVM.
- [ ] Compare Containerlab, Mininet and CORE on isolated Linux hosts.
- [ ] Validate recovery and segmentation before ranking.
Use local KVM for the baseline. Cross-VM trials need a dedicated private link because CI guests are isolated.
Unit and positive tests cover placement. Negative tests cover invalid size.
Stress exercises a million nodes. Integration requires real engines.
Chaos covers WAN loss. Load measures sustained telemetry and errors.
Mutation must detect dropped dependencies.

One local run of `make benchmark` built 1,000,000 synthetic nodes and counted 1,749,993 edges in 11,528 microseconds. Four logical workers had 749,997 cross-worker edges. No packets or actual workers were involved.

## Live reference
Run `make reference` on the Linux workstation with KVM access. It boots the checksum-verified Ubuntu cloud image twice using temporary overlays. The guest has a one-port virtual hub with no uplink. The two paths are veth pairs inside the guest. The runner waits for carrier notifications before checking the selected static route and a single ICMP exchange per phase. Timing measures neither convergence nor sustained availability.

Keep the two CI job slots separate from the number of logical partitions. No runner registration, shared-network change or host package installation is required for this reference. Engine-specific packages are still needed for comparison.

## Engine comparison
- [ ] Pin engine artifacts for the Ubuntu guest without changing the host.
- [ ] Run identical static routes, link outage, restoration and isolation checks.
- [ ] Capture engine-specific timings and report missing evidence.
- [ ] Exercise cross-worker dependencies separately from single-guest trials.
Use an offline payload disk for repeatability. Limit the first comparison to defensive tests on synthetic endpoints.
