# Design

## Context

att reads atuin through `internal/atuin.Client`, which runs the `atuin` binary
through a replaceable `Runner`. A thread carries `harness`, `session_id`,
`atuin_id` and `cwd`, which is everything a continue needs. atuin itself can
fork a thread (`atuin threads resume --fork`), but always in the recorded
directory and with no option to choose another one.

Each agent ties a session to a directory differently:

| Agent       | Where the directory lives                                         |
|-------------|-------------------------------------------------------------------|
| claude-code | the folder `~/.claude/projects/<encoded cwd>/` holding the jsonl  |
| codex       | `session_meta.cwd` in the rollout and `threads.cwd` in its sqlite |
| opencode    | `session_v2.directory` and `project_id` in `opencode.db`          |

## Goals / Non-Goals

**Goals:**

- Use each agent's own supported command wherever one exists, so att writes
  into an agent's store only where no command does the job.
- Keep every per-agent recipe testable without running the agents.

**Non-Goals:**

- Moving a session (deleting the original).
- Continuing in a different agent (bean `atuin-threads-tui-of91`).
- Rewriting the `cwd` fields inside a claude-code jsonl; claude finds a session
  by its folder, and `claude-move-project` already works without the rewrite.

## Decisions

### Per-agent recipes

A new package `internal/resume` turns a thread and a target directory into a
plan: zero or more preparation steps that run without a terminal, followed by
one interactive command that runs in the target directory.

| Agent       | Preparation                                                                                     | Interactive command                 |
|-------------|-------------------------------------------------------------------------------------------------|-------------------------------------|
| codex       | none                                                                                            | `codex fork <session_id> -C <dir>`  |
| opencode    | `opencode api POST /api/session/<session_id>/fork`, read the new id, then `opencode api POST /api/session/<new>/move -d {"directory":"<dir>"}` | `opencode --session <new>` |
| claude-code | `atuin threads resume --fork --print <atuin_id>`, read the new id, move its session file        | `claude --resume <new>`             |

- codex: `-C` sets codex's resume cwd mode to "current"
  (`codex-rs/tui/src/session_resume.rs`), so the fork is written in `<dir>`
  without a prompt. Codex creates the new id itself. Alternative considered:
  atuin fork plus rewriting the rollout and the sqlite row; rejected because a
  supported command exists.
- opencode: `SessionMove` (`packages/core/src/session/move.ts`) resolves the
  project for the new directory and moves child sessions. Writing
  `opencode.db` by hand was rejected: its schema has seen about twenty
  migrations recently, and `project_id` depends on the git root of the target.
- claude-code: claude has no command to fork into another folder. atuin's
  fork creates the new id; att then moves that one new file. The source file
  is found by globbing `~/.claude/projects/*/<new>.jsonl` rather than by
  encoding the old directory, so att does not depend on claude's encoding of
  the source path. The target folder is the target directory with every
  character outside `[A-Za-z0-9]` replaced by `-`, the same rule as
  `claude-move-project`. A sibling folder `<new>/` (subagents, tool output)
  moves along when present. When source and target folder are the same, the
  move is skipped.

The recipes run through a runner interface, like `atuin.Client`, so tests
check the exact commands and feed canned output.

### Running the agent

Preparation runs in a `tea.Cmd` while the status shows `continuing...`. The
interactive command runs through `tea.ExecProcess` with its working directory
set to the target, so att suspends, the agent owns the terminal, and att
resumes afterwards and reloads the list. Alternative considered: quit att and
`exec` the agent; rejected because returning to the browser after a session
matches how export and select keep the user in att.

### Confirmation

A new mode `modeConfirm` shows one line, `continue "<title>" in <dir>? y/n`,
and remembers the mode it came from so `n` and `esc` return there. Binaries
are checked with the model's existing `lookPath` detector before the line is
shown.

### Key

`c` is free in both the list and the detail view. att has no menu, so the
action is a key named in the hint line, like `e` export.

## Risks / Trade-offs

- [atuin's `--print` output format changes] -> parse only the last token after
  `--resume`, test against the format seen in atuin 18.24, and report the
  unparsed output in the status when it does not match.
- [`opencode api` needs opencode's background service] -> the command starts or
  reaches it itself; on failure the error text is shown and nothing else runs.
- [codex `-C` behaviour was read from current source, not tested on the
  installed 0.146.0] -> verify by hand once during implementation.
- [claude changes how it names project folders, for example for very long
  paths] -> the source is found by glob; only the target name relies on the
  encoding, and a wrong target shows up as "no conversation found" when
  resuming, with the file still in place to move by hand.
- [A failed preparation leaves a forked session behind in the old directory]
  -> acceptable: the original is untouched and the fork is a normal session.

## Migration Plan

None. Removing the per-agent recipes in favour of an atuin `--dir` option is
tracked in bean `atuin-threads-tui-rtzq`.
