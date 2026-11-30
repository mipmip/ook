package ui

import (
	"context"
	"fmt"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mipmip/atuin-threads-tui/internal/atuin"
	"github.com/mipmip/atuin-threads-tui/internal/resume"
)

type continuer interface {
	Check(atuin.Thread) error
	Prepare(context.Context, atuin.Thread, string) (resume.Command, error)
}

type preparedMsg struct {
	command resume.Command
	err     error
}

type agentDoneMsg struct {
	err error
}

func execAgent(command resume.Command) tea.Cmd {
	cmd := exec.Command(command.Args[0], command.Args[1:]...)
	cmd.Dir = command.Dir
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return agentDoneMsg{err: err}
	})
}

func (m Model) startContinue(thread atuin.Thread) (tea.Model, tea.Cmd) {
	if err := m.continuer.Check(thread); err != nil {
		m.continueNote = err.Error()
		m.continueFailed = true
		return m, nil
	}
	m.confirmThread = thread
	m.confirmFrom = m.mode
	m.mode = modeConfirm
	return m, nil
}

func (m Model) handleConfirmKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y":
		m.mode = m.confirmFrom
		m.continueNote = "continuing..."
		m.continueFailed = false
		return m, m.prepareContinue()
	case "n", "esc", "q":
		m.mode = m.confirmFrom
	}
	return m, nil
}

func (m Model) prepareContinue() tea.Cmd {
	thread := m.confirmThread
	dir := m.dir
	c := m.continuer
	return func() tea.Msg {
		command, err := c.Prepare(context.Background(), thread, dir)
		return preparedMsg{command: command, err: err}
	}
}

func (m Model) handlePrepared(msg preparedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.continueNote = msg.err.Error()
		m.continueFailed = true
		return m, nil
	}
	m.continueNote = ""
	return m, m.runAgent(msg.command)
}

func (m Model) handleAgentDone(msg agentDoneMsg) (tea.Model, tea.Cmd) {
	m.mode = modeList
	m.detail = detailRendering{}
	m.rendering = false
	m.continueNote = ""
	m.continueFailed = false
	if msg.err != nil {
		m.continueNote = fmt.Sprintf("continue: agent exited: %v", msg.err)
		m.continueFailed = true
	}
	m.loading = true
	m.err = nil
	m.searchQuery = ""
	return m, m.listThreads()
}

func (m Model) confirmLine() string {
	return fmt.Sprintf("continue %q in %s? y/n", titleLabel(m.confirmThread), m.dir)
}

func (m Model) screenMode() mode {
	if m.mode == modeConfirm {
		return m.confirmFrom
	}
	return m.mode
}
