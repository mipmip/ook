## MODIFIED Requirements

### Requirement: Export a selection or a thread to a file

The view SHALL write the selection to a file with `w` and the whole thread with
`e`. The file SHALL be named `ook-<short id>-<first>-<last>.md` in the working
directory, SHALL be created only when it does not exist yet, and the status
line SHALL report the path.

#### Scenario: Write the selection

- **WHEN** `w` is pressed with messages 12 to 14 of `fd025611` selected
- **THEN** the file `ook-fd025611-12-14.md` is written and its path is shown

#### Scenario: Export the whole thread

- **WHEN** `e` is pressed in the conversation view
- **THEN** every visible message of the thread is written to one file

#### Scenario: Existing file is not overwritten

- **WHEN** the target file already exists
- **THEN** nothing is written and the status says the file exists

#### Scenario: Written file follows the filter

- **WHEN** thinking is hidden and the thread is exported
- **THEN** the file holds no reasoning text
