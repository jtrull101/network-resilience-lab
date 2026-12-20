# Set freshness and recovery limits per service

The candidate can meet P95 while individual readings still miss the fixed 100 ms deadline.

- [ ] Separate per-reading deadlines, allowed late counts and recovery budgets from the percentile target.
- [ ] Apply the same policy to both revisions and report each failed limit.
- [ ] Replay a trace with six late readings. Verify a zero-miss policy fails even when P95 passes.
