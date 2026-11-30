---
# atuin-threads-tui-rtzq
title: Use atuin threads resume --dir once atuin supports it
status: draft
type: task
priority: low
created_at: 2026-11-30T15:22:34Z
updated_at: 2026-11-30T15:22:34Z
---

Continue or move a session into the current directory is first built by forking with `atuin threads resume --fork` and then rewriting each agent's own store (claude, codex, opencode) in att.

As soon as atuin supports a target directory on resume/fork (e.g. `--dir <path>`), drop the per-agent store writing in att and let atuin write the session in the new directory.
