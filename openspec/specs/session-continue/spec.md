# session-continue Specification

## Purpose
Continue a captured agent thread as a new session of the same agent in the
directory att was started in, so a conversation survives a moved or renamed
project.

## Requirements

### Requirement: Offer continue in list and detail

The list and the detail view SHALL offer `c` to continue the selected or open
thread in the directory att was started in, and both hint lines SHALL name it.

#### Scenario: Key from the list

- **WHEN** a codex thread is selected in the list and `c` is pressed
- **THEN** att asks for confirmation for that thread

#### Scenario: Key from the detail view

- **WHEN** an opencode thread is open and `c` is pressed
- **THEN** att asks for confirmation for the open thread

#### Scenario: Hint lines

- **WHEN** the list or the detail view is shown
- **THEN** its hint line contains `c continue here`

### Requirement: Confirm before writing

Before creating a session att SHALL show one confirmation line naming the
thread title and the target directory, and SHALL continue only on `y`.

#### Scenario: Confirmed

- **WHEN** the confirmation is shown and `y` is pressed
- **THEN** att starts the fork for that thread

#### Scenario: Cancelled

- **WHEN** the confirmation is shown and `n` or `esc` is pressed
- **THEN** no command runs and the previous view is shown unchanged

### Requirement: Supported agents only

Continue SHALL be available for threads of claude-code, codex and opencode.
For any other agent `c` SHALL show a note naming the agent and SHALL run
nothing.

#### Scenario: Unsupported agent

- **WHEN** an amp thread is selected and `c` is pressed
- **THEN** the status shows `continue: amp is not supported` and no
  confirmation is shown

### Requirement: New session in the current directory

A confirmed continue SHALL create a new session of the same agent with a new
id, whose working directory is the directory att was started in, and SHALL
resume that new session. The original session SHALL remain unchanged and
resumable from its own directory.

#### Scenario: Thread from a moved project

- **GIVEN** a claude-code thread recorded in `/old/proj`
- **WHEN** att runs in `/new/proj` and continue is confirmed
- **THEN** the agent resumes a session with a different id in `/new/proj`,
  and the original session id still resumes in `/old/proj`

#### Scenario: Same directory

- **WHEN** the thread was recorded in the directory att runs in and continue is
  confirmed
- **THEN** a new session with a new id is created there, as a fork

### Requirement: Return to att after the agent

While the agent runs att SHALL hand it the terminal. When the agent exits att
SHALL redraw and reload the thread list.

#### Scenario: Agent exits

- **WHEN** the resumed agent exits
- **THEN** att shows the list again and requests a fresh thread list

### Requirement: Report failures without side effects on the original

When a step fails att SHALL show the failing command and its error text in
the status and SHALL leave the original session untouched.

#### Scenario: Fork command fails

- **WHEN** the agent's fork command exits non-zero with `server not running`
- **THEN** the status shows the command and `server not running`, the agent is
  not started, and the original session is unchanged

#### Scenario: Agent missing

- **WHEN** the agent's binary is not on PATH and continue is confirmed
- **THEN** the status names the missing binary and no command runs
