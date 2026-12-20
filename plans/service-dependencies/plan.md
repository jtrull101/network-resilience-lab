# Replay multiple dependent services

The current scenario follows one controller and one broker.

- [ ] Represent dependencies between sites, DNS, brokers and local controllers.
- [ ] Run concurrent service checks and attribute each failure to the affected dependency.
- [ ] Stop a shared broker. Verify both clients lose telemetry, local control continues and an unrelated site stays healthy.
