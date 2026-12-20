# Test the guest scripts and evidence checks with deliberately broken inputs

Gremlins covers production Go. Shell scripts and Go test helpers are outside that count.

- [ ] Pin tooling and identify guest actions and evidence checks to mutate.
- [ ] Run each mutation against isolated fixtures and fail CI on surviving mutations.
- [ ] Show that bypassing the link cut, dropping an acknowledgement or omitting recovery fails the suite.
