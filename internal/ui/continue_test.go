package ui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mipmip/atuin-threads-tui/internal/atuin"
	"github.com/mipmip/atuin-threads-tui/internal/resume"
)

type fakeContinuer struct {
	checkErr   error
	command    resume.Command
	prepareErr error
	prepared   []atuin.Thread
	dirs       []string
}

func (f *fakeContinuer) Check(t atuin.Thread) error {
	if f.checkErr != nil {
		return f.checkErr
	}
	if !resume.Supported(t.Harness) {
		return resume.UnsupportedError{Harness: t.Harness}
	}
	return nil
}

func (f *fakeContinuer) Prepare(_ context.Context, t atuin.Thread, dir string) (resume.Command, error) {
	f.prepared = append(f.prepared, t)
	f.dirs = append(f.dirs, dir)
	return f.command, f.prepareErr
}

type agentRecorder struct {
	commands []resume.Command
}

func (r *agentRecorder) run(c resume.Command) tea.Cmd {
	r.commands = append(r.commands, c)
	return func() tea.Msg { return agentDoneMsg{} }
}

func continueModel(t *testing.T, threads []atuin.Thread, c *fakeContinuer, r *agentRecorder) (Model, *fakeSource) {
	t.Helper()
	source := &fakeSource{threads: threads, conversation: sampleConversation()}
	m := New(source)
	m.dir = "/new/proj"
	m.continuer = c
	m.runAgent = r.run
	m.width = 140
	return runInit(t, m), source
}

func TestContinueFromListConfirmsAndRuns(t *testing.T) {
	c := &fakeContinuer{command: resume.Command{Dir: "/new/proj", Args: []string{"codex", "fork", "x", "-C", "/new/proj"}}}
	r := &agentRecorder{}
	m, source := continueModel(t, sampleThreads(), c, r)

	m, _ = pressRune(t, m, 'j')
	m, _ = pressRune(t, m, 'j')
	m, cmd := pressRune(t, m, 'c')
	if cmd != nil || m.mode != modeConfirm {
		t.Fatalf("mode = %v, want confirm", m.mode)
	}
	status := plain(m.status())
	if status != `continue "(untitled)" in /new/proj? y/n` {
		t.Fatalf("status = %q", status)
	}
	if hints := plain(m.hints()); hints != "y continue · n cancel" {
		t.Fatalf("hints = %q", hints)
	}
	if view := plain(m.View()); !strings.Contains(view, "OpenSpec and Beans") {
		t.Fatalf("list should stay visible behind the confirmation:\n%s", view)
	}

	m, cmd = pressRune(t, m, 'y')
	if m.mode != modeList || plain(m.status()) != "continuing..." {
		t.Fatalf("mode %v status %q", m.mode, plain(m.status()))
	}
	m, cmd = feed(t, m, cmd())
	if len(c.prepared) != 1 || c.prepared[0].Harness != "codex" || c.dirs[0] != "/new/proj" {
		t.Fatalf("prepared %+v in %v", c.prepared, c.dirs)
	}
	if len(r.commands) != 1 || !reflect.DeepEqual(r.commands[0], c.command) {
		t.Fatalf("agent commands %+v", r.commands)
	}

	source.threads = sampleThreads()[:1]
	m, cmd = feed(t, m, cmd())
	if !m.loading || cmd == nil {
		t.Fatal("agent exit should reload the list")
	}
	m, _ = feed(t, m, cmd())
	if len(m.threads) != 1 || m.mode != modeList {
		t.Fatalf("threads %d mode %v", len(m.threads), m.mode)
	}
}

func TestContinueFromDetail(t *testing.T) {
	c := &fakeContinuer{command: resume.Command{Args: []string{"opencode"}}}
	r := &agentRecorder{}
	m, _ := continueModel(t, sampleThreads(), c, r)
	m, cmd := press(t, m, tea.KeyEnter)
	m, _ = feed(t, m, cmd())
	if m.mode != modeDetail {
		t.Fatalf("mode %v", m.mode)
	}

	m, _ = pressRune(t, m, 'c')
	if m.mode != modeConfirm || m.confirmFrom != modeDetail {
		t.Fatalf("mode %v from %v", m.mode, m.confirmFrom)
	}
	if !strings.Contains(plain(m.View()), "hello there") {
		t.Fatal("detail should stay visible behind the confirmation")
	}
	m, cmd = pressRune(t, m, 'y')
	if m.mode != modeDetail {
		t.Fatalf("mode %v", m.mode)
	}
	m, cmd = feed(t, m, cmd())
	m, _ = feed(t, m, cmd())
	if len(c.prepared) != 1 || c.prepared[0].Title != "OpenSpec and Beans project bootstrap" {
		t.Fatalf("prepared %+v", c.prepared)
	}
	if m.mode != modeList {
		t.Fatalf("after the agent mode = %v, want list", m.mode)
	}
}

func TestContinueCancel(t *testing.T) {
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune{'n'}},
		{Type: tea.KeyEsc},
	} {
		c := &fakeContinuer{}
		r := &agentRecorder{}
		m, _ := continueModel(t, sampleThreads(), c, r)
		m, _ = pressRune(t, m, 'c')
		m, cmd := feed(t, m, key)
		if cmd != nil || m.mode != modeList || len(c.prepared) != 0 || len(r.commands) != 0 {
			t.Fatalf("%v: mode %v cmd %v prepared %d", key, m.mode, cmd, len(c.prepared))
		}
		if status := plain(m.status()); status != "3 threads" {
			t.Fatalf("status %q", status)
		}
	}
}

func TestContinueOtherKeysWhileConfirming(t *testing.T) {
	m, _ := continueModel(t, sampleThreads(), &fakeContinuer{}, &agentRecorder{})
	m, _ = pressRune(t, m, 'c')
	m, _ = pressRune(t, m, 'j')
	if m.mode != modeConfirm || m.cursor != 0 {
		t.Fatalf("mode %v cursor %d", m.mode, m.cursor)
	}
}

func TestContinueUnsupported(t *testing.T) {
	threads := []atuin.Thread{{Harness: "amp", AtuinID: "01aa", Title: "amp thread"}}
	c := &fakeContinuer{}
	m, _ := continueModel(t, threads, c, &agentRecorder{})
	m, cmd := pressRune(t, m, 'c')
	if cmd != nil || m.mode != modeList {
		t.Fatalf("mode %v", m.mode)
	}
	if status := plain(m.status()); status != "continue: amp is not supported" {
		t.Fatalf("status %q", status)
	}
	m, _ = pressRune(t, m, 'j')
	if status := plain(m.status()); status != "1 threads" {
		t.Fatalf("note should clear on the next key, status %q", status)
	}
}

func TestContinueMissingBinary(t *testing.T) {
	c := &fakeContinuer{checkErr: resume.MissingBinaryError{Binary: "codex"}}
	m, _ := continueModel(t, sampleThreads(), c, &agentRecorder{})
	m, _ = pressRune(t, m, 'c')
	if m.mode != modeList || plain(m.status()) != "continue: codex not found on PATH" {
		t.Fatalf("mode %v status %q", m.mode, plain(m.status()))
	}
	if len(c.prepared) != 0 {
		t.Fatal("nothing may run")
	}
}

func TestContinueFailureShowsCommand(t *testing.T) {
	c := &fakeContinuer{prepareErr: resume.StepError{
		Command: []string{"opencode", "api", "POST", "/api/session/s/fork"},
		Err:     errors.New("server not running"),
	}}
	r := &agentRecorder{}
	m, _ := continueModel(t, sampleThreads(), c, r)
	m, _ = pressRune(t, m, 'c')
	m, cmd := pressRune(t, m, 'y')
	m, cmd = feed(t, m, cmd())
	if cmd != nil || len(r.commands) != 0 {
		t.Fatal("agent must not start")
	}
	want := "continue: opencode api POST /api/session/s/fork: server not running"
	if status := plain(m.status()); status != want {
		t.Fatalf("status %q", status)
	}
}

func TestAgentExitError(t *testing.T) {
	m, _ := continueModel(t, sampleThreads(), &fakeContinuer{}, &agentRecorder{})
	m, _ = feed(t, m, agentDoneMsg{err: errors.New("exit status 1")})
	if !m.continueFailed || !strings.Contains(m.continueNote, "exit status 1") {
		t.Fatalf("note %q", m.continueNote)
	}
}

func TestContinueHints(t *testing.T) {
	m, _ := continueModel(t, sampleThreads(), &fakeContinuer{}, &agentRecorder{})
	if !strings.Contains(plain(m.hints()), "c continue here") {
		t.Fatalf("list hints %q", plain(m.hints()))
	}
	m.mode = modeDetail
	if !strings.Contains(plain(m.hints()), "c continue here") {
		t.Fatalf("detail hints %q", plain(m.hints()))
	}
}

func TestHintsNeverWrap(t *testing.T) {
	m, _ := continueModel(t, sampleThreads(), &fakeContinuer{}, &agentRecorder{})
	m.width = 40
	lines := strings.Split(plain(m.View()), "\n")
	if last := lines[len(lines)-1]; len([]rune(last)) > 40 || !strings.HasSuffix(last, "…") {
		t.Fatalf("hint line %q", last)
	}
}

func TestExecAgentBuildsCommand(t *testing.T) {
	if cmd := execAgent(resume.Command{Dir: "/tmp", Args: []string{"true"}}); cmd == nil {
		t.Fatal("want a command")
	}
}
