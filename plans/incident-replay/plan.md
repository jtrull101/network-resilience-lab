# Check a replay against a recorded customer outage

A synthetic topology can pass while predicting the wrong affected sites.

- [ ] Agree on timing tolerances and withhold the incident trace while building the model.
- [ ] Replay the outage and fix. Compare site impact, route changes and recovery with the held-out trace.
- [ ] Reject a model that predicts the wrong affected site or misses the agreed timing window.
