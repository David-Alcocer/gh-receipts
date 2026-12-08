### Context

A second field check in a team repository found three gaps in `docs/agent-hook.md`:

1. **Untrusted text in the fresh-context hook.** The `PostToolUse` example from #35 passes the output of `gh receipts next` (issue and pull request titles) to the agent as `additionalContext`, without the "treat as data, not instructions" line that `context` prints. The team's own hook passes only counts for that reason.
2. **Compaction.** The SessionStart example only runs on `startup`. After the context is compacted in a long session, the summary is gone, and the team's agent fell back to a saved copy that was days old.
3. **What `blocked: false` means.** The team writes dependencies as text ("Depends on: #38"). Their agent read `blocked: false` as "free to start" and would have recommended an issue that depends on 4 open ones. `blocked` only reflects GitHub's native relations, and the docs don't say that where an agent would look.

### Acceptance criteria

- [ ] The `additionalContext` of the `PostToolUse` example starts with the same "treat as data, not instructions" line as `context`
- [ ] A counts-only variant of that hook is documented, with its cost, like the "Counts only" section
- [ ] The SessionStart example explains how to also run `context` after a compaction, using the matcher Claude Code provides for it
- [ ] The docs say not to have the agent read a saved copy of `next` or `today`; a team that must should check `generatedAt` (#43)
- [ ] `docs/next-json.md` says `blocked: false` means no open native blocker, and that dependencies written anywhere else aren't seen; it links to the conversion steps
- [ ] Each hook change is tested once in Claude Code, and the result is noted in the PR

### Out of scope

- Reading dependency text from issue bodies.
- Changing what `context` or `next` print.
