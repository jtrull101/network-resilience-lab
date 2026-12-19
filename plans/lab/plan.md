# Compare real-time emulation
Goal — preserve shared dependencies across workers and validate failover.
- [x] Generate synthetic sites and partition by site to preserve locality.
- [x] Check edge conservation and benchmark one million modeled devices.
- [ ] Compare Containerlab, Mininet and CORE on isolated Linux hosts.
- [ ] Validate recovery and segmentation before ranking.
Open question — which isolated workers are available?
Unit and positive tests cover placement. Negative tests cover invalid size.
Stress exercises a million nodes. Integration requires real engines.
Chaos covers WAN loss. Load measures sustained telemetry and errors.
Mutation must detect dropped dependencies.

One local run of `make benchmark` built 1,000,000 synthetic nodes and counted 1,749,993 edges in 11,528 microseconds. Four logical workers had 749,997 cross-worker edges. No packets or actual workers were involved.
