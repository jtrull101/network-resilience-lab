# Run one scenario across multiple workers

The graph benchmark counts cross-worker links. Live replay runs inside one VM per revision.

- [ ] Keep local control loops together and preserve shared dependencies at worker boundaries.
- [ ] Compare a single-worker run with the same topology split across two workers.
- [ ] Measure timing drift and service outcomes. Interrupt one worker and reject incomplete evidence.
