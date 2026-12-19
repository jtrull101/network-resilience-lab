# Topology replay

Prove that changing a network definition alone can repair an observed service failure.

- [ ] Validate strict JSON, resolve the dependency and analyze single-link failures.
- [ ] Build fresh, disconnected Linux guests and exercise the same loaded fault.
- [ ] Gate the candidate against fixed expectations and publish comparable evidence.
- [ ] Compare Git revisions and validate local gates.

Use Linux namespaces for the first compiler target. Keep controller, broker, fault and budget independent of topology changes. Use deterministic shortest paths in link order. Unsupported scenarios fail closed.

| Coverage | Scenario |
|---|---|
| Unit | Resolve forward and reverse paths |
| Integration | Fresh KVM overlays with real TCP |
| Positive | Restore a healthy service |
| Negative | Invalid graph, partition and unchanged broken candidate |
| Stress | Maximum supported topology and overflow |
| Chaos | Cut and restore a primary link |
| Load | 450 frames at 160 Mbps |
| Mutation | Production Go via Gremlins |
