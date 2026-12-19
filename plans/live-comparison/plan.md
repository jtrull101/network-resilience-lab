# Live comparison in CI

Run the three endpoint backends against one disconnected Linux reference in disposable KVM guests. Keep the existing recorded regression tests available independently.

- [x] Group make targets and retain default checks.
- [ ] Exercise the reference and require synthetic rates and label forwarding before comparing engines.
- [x] Report setup, guest memory, RTT, transition and forwarding observations, including failed and blocked trials.
- [ ] Validate the workflow on the workstation runner.

Unit and negative tests cover the report and missing evidence. Integration and positive tests use three engines. Stress uses 100 endpoints. Chaos and load exercise carrier changes and bounded packet bursts. Run production Go mutation gates. Trial harness mutation remains outside the existing tool's scope.

## Reading the workflow

The Quality workflow runs ordinary checks and a separate live job. The live job uses the existing on-demand Ubuntu workstation VM. It requires nested KVM and installs the guest tools from the runner's signed Ubuntu snapshot. Each trial gets an isolated overlay, two virtual CPUs and 1,536 MiB. The matrix runs two guests at a time with the existing 120-second guest deadline. Run `make compare` locally with the workstation prerequisites in [the routing method](../routing/method.md). The CI-only bootstrap belongs in a disposable VM.

The summary lists the two reference protocols first. Admission requires both to pass. All three backends then run the two protocols and two static density trials each. A failed guest is reported separately from a trial blocked by reference failure. Infrastructure setup failures appear in the prerequisite step. The job log includes the complete guest evidence and per-trial RESULT JSON.

The tests exercise Mininet's mnexec, CORE's vnoded and Containerlab Linux nodes. Linux and FRR provide common forwarding and routing. At 10 and 100 endpoints, every additional pair must pass a reachability check before the focal pair loses its primary link. Setup and memory cover endpoint provisioning and wiring before routing startup. Memory includes guest-wide variation. One measurement per case is a feasibility check, not a ranking or a production capacity estimate.
