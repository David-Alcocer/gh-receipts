### Context

A team's agent read a saved copy of `next --json` that was 3 days old, after a long session continued past a context compaction. It listed closed work as pending and still had `schemaVersion: 1`. Nothing in the file said how old it was: `next`, `today` and `criteria` don't include when they ran. Only `health` has it, as `until`.

Any consumer that keeps a copy, a script, a cache or an agent, needs to know its age to decide whether to trust it.

### Acceptance criteria

- [ ] `next --json`, `today --json` and `criteria --json` include `generatedAt`: when the command ran, in RFC 3339 UTC
- [ ] The change is additive, so each `schemaVersion` stays the same
- [ ] `docs/next-json.md`, `docs/today-json.md` and `docs/criteria-json.md` document the field; `docs/health-json.md` says `until` plays the same role
- [ ] `docs/agent-hook.md` shows how to check the age of a saved copy with `jq`
- [ ] Tests use a fixed clock, without network

### Notes and hints

- The commands already take a clock in their deps for `today`'s window; `next` and `criteria` may need one.

### Out of scope

- Refusing to read or refreshing a saved copy: that's the consumer's decision.
- Changing `health`'s `until`.
