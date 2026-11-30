# Proposal

## Why

After a project is moved or renamed, its earlier agent sessions stay tied to
the old directory. `atuin threads resume` always changes back to the recorded
directory, so there is no way to pick up an old conversation in the project's
new place.

## What Changes

- Add `c` to the list and to the detail view: "continue in this directory".
  att has no menu, so the action is a key with a hint, like `e` export.
- The action forks the selected thread into a new session with a new id, in
  the directory att was started in, and resumes it there. The original session
  is left as it is.
- Before anything is written, att asks for confirmation and names the thread
  and the target directory.
- Supported agents: claude-code, codex and opencode. For any other agent the
  key shows a note and does nothing.
- att suspends while the agent runs and comes back afterwards with a reloaded
  list.
- Moving a session (removing the original) is out of scope.
- This is the first path where att writes: it creates sessions through each
  agent's own command line, and for claude-code it moves one session file.

## Capabilities

### New Capabilities

- `session-continue`: continue a captured thread as a new session of the same
  agent in the current directory.

### Modified Capabilities

None.

## Impact

`internal/resume/` (new: per-agent recipes, run through a command runner
for tests), `internal/ui/app.go` (key, confirmation mode, exec), and
`internal/ui/view.go` (hints, confirmation line), README key list. Depends at
runtime on the `atuin`, `claude`, `codex` and `opencode` binaries already
installed; no new Go dependency.

Bean `atuin-threads-tui-rtzq` tracks replacing the per-agent recipes with an
atuin `--dir` option once atuin supports it. Bean `atuin-threads-tui-of91`
(continue in another agent) may later share this action.

## Bean

`atuin-threads-tui-tbhx`
