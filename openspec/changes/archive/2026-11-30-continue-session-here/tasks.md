# Tasks: continue-session-here

## 1. Per-agent recipes

- [x] 1.1 Create `internal/resume` with a plan type (preparation steps plus one
      interactive command with a working directory) and a runner interface;
      verify `go build ./...` passes
- [x] 1.2 Implement the codex recipe (`codex fork <session_id> -C <dir>`, no
      preparation); verify a unit test asserts the exact command and directory
- [x] 1.3 Implement the opencode recipe: fork through `opencode api`, read the
      new id from its JSON, move through `opencode api` with the target
      directory, resume with `opencode --session <new>`; verify unit tests with
      canned fork output, a malformed response, and a failing move
- [x] 1.4 Implement the claude-code recipe: run `atuin threads resume --fork
      --print <atuin_id>`, parse the new id, glob the source file, move it and
      a sibling `<new>/` folder into the encoded target folder, skip when the
      folders match; verify unit tests on a temporary home for the move, the
      sibling folder, the same-folder case, and unparseable atuin output
- [x] 1.5 Return an "unsupported" error for every other harness and a
      "missing binary" error from a lookPath check; verify unit tests for both
- [x] 1.6 Check the package coverage against the `>=80%` core gate with
      `nix flake check`

## 2. Continue from the UI

- [x] 2.1 Add `c` to the list and the detail view; for unsupported agents set
      the status to `continue: <agent> is not supported`; verify UI tests for
      both views and an unsupported thread
- [x] 2.2 Add `modeConfirm` with the line `continue "<title>" in <dir>? y/n`,
      returning to the previous view on `n` or `esc`; verify UI tests for
      confirm, cancel and the rendered line
- [x] 2.3 Run preparation in a `tea.Cmd` with status `continuing...`, then the
      interactive command through `tea.ExecProcess`, and reload the list when it
      returns; verify UI tests with a fake runner that the commands run in order
      and the list is requested again
- [x] 2.4 Show the failing command and error text in the status when a step
      fails, without starting the agent; verify a UI test with a failing fork
- [x] 2.5 Add `c continue here` to the list and detail hint lines and to the
      README key list; verify the hint tests and read the README section

## 3. Verify by hand

- [x] 3.1 Continue a claude-code thread from another directory and confirm
      `claude` resumes it with a new id in att's directory while the original
      still resumes in its own
- [x] 3.2 Continue a codex thread from another directory with codex 0.146.0 and
      confirm the new rollout's `session_meta.cwd` is att's directory
- [x] 3.3 Continue an opencode thread from another directory and confirm the new
      session's directory in `opencode session list` run from att's directory
- [x] 3.4 Run `nix flake check` and confirm build, vet, tests and the coverage
      gate pass

## Workflow follow-up

- Archive the change and set `openspec-link` on bean `atuin-threads-tui-tbhx`.
