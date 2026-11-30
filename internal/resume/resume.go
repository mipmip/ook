package resume

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mipmip/atuin-threads-tui/internal/atuin"
)

type Runner func(ctx context.Context, args ...string) ([]byte, error)

type Command struct {
	Dir  string
	Args []string
}

type UnsupportedError struct {
	Harness string
}

func (e UnsupportedError) Error() string {
	return fmt.Sprintf("continue: %s is not supported", e.Harness)
}

type MissingBinaryError struct {
	Binary string
}

func (e MissingBinaryError) Error() string {
	return fmt.Sprintf("continue: %s not found on PATH", e.Binary)
}

type StepError struct {
	Command []string
	Err     error
}

func (e StepError) Error() string {
	return fmt.Sprintf("continue: %s: %v", strings.Join(e.Command, " "), e.Err)
}

func (e StepError) Unwrap() error { return e.Err }

type Continuer struct {
	run      Runner
	lookPath func(string) (string, error)
	home     string
}

type Option func(*Continuer)

func WithRunner(r Runner) Option {
	return func(c *Continuer) { c.run = r }
}

func WithLookPath(f func(string) (string, error)) Option {
	return func(c *Continuer) { c.lookPath = f }
}

func WithHome(home string) Option {
	return func(c *Continuer) { c.home = home }
}

func New(opts ...Option) *Continuer {
	home, _ := os.UserHomeDir()
	c := &Continuer{run: execRunner, lookPath: exec.LookPath, home: home}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

var binaries = map[string][]string{
	"claude-code": {"atuin", "claude"},
	"codex":       {"codex"},
	"opencode":    {"opencode"},
}

func Supported(harness string) bool {
	_, ok := binaries[harness]
	return ok
}

func (c *Continuer) Check(t atuin.Thread) error {
	needed, ok := binaries[t.Harness]
	if !ok {
		return UnsupportedError{Harness: t.Harness}
	}
	for _, name := range needed {
		if _, err := c.lookPath(name); err != nil {
			return MissingBinaryError{Binary: name}
		}
	}
	return nil
}

func (c *Continuer) Prepare(ctx context.Context, t atuin.Thread, dir string) (Command, error) {
	if err := c.Check(t); err != nil {
		return Command{}, err
	}
	switch t.Harness {
	case "codex":
		return Command{Dir: dir, Args: []string{"codex", "fork", t.SessionID, "-C", dir}}, nil
	case "opencode":
		return c.prepareOpencode(ctx, t, dir)
	default:
		return c.prepareClaude(ctx, t, dir)
	}
}

func (c *Continuer) step(ctx context.Context, args ...string) ([]byte, error) {
	out, err := c.run(ctx, args...)
	if err != nil {
		return nil, StepError{Command: args, Err: err}
	}
	return out, nil
}

func (c *Continuer) prepareOpencode(ctx context.Context, t atuin.Thread, dir string) (Command, error) {
	fork := []string{"opencode", "api", "POST", "/api/session/" + t.SessionID + "/fork", "-d", "{}"}
	out, err := c.step(ctx, fork...)
	if err != nil {
		return Command{}, err
	}

	var response struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out, &response); err != nil || response.Data.ID == "" {
		return Command{}, StepError{Command: fork, Err: fmt.Errorf("no session id in %q", strings.TrimSpace(string(out)))}
	}
	id := response.Data.ID

	body, err := json.Marshal(map[string]string{"directory": dir})
	if err != nil {
		return Command{}, err
	}
	if _, err := c.step(ctx, "opencode", "api", "POST", "/api/session/"+id+"/move", "-d", string(body)); err != nil {
		return Command{}, err
	}
	return Command{Dir: dir, Args: []string{"opencode", "--session", id}}, nil
}

func (c *Continuer) prepareClaude(ctx context.Context, t atuin.Thread, dir string) (Command, error) {
	fork := []string{"atuin", "threads", "resume", "--fork", "--print", t.AtuinID}
	out, err := c.step(ctx, fork...)
	if err != nil {
		return Command{}, err
	}
	id, ok := resumedID(string(out))
	if !ok {
		return Command{}, StepError{Command: fork, Err: fmt.Errorf("no session id in %q", strings.TrimSpace(string(out)))}
	}
	if err := c.moveClaude(id, dir); err != nil {
		return Command{}, err
	}
	return Command{Dir: dir, Args: []string{"claude", "--resume", id}}, nil
}

func resumedID(out string) (string, bool) {
	fields := strings.Fields(out)
	for i := len(fields) - 2; i >= 0; i-- {
		if fields[i] == "--resume" {
			return fields[i+1], true
		}
	}
	return "", false
}

var nonAlnum = regexp.MustCompile(`[^A-Za-z0-9]`)

func ClaudeProjectDir(home, dir string) string {
	return filepath.Join(home, ".claude", "projects", nonAlnum.ReplaceAllString(dir, "-"))
}

func (c *Continuer) moveClaude(id, dir string) error {
	matches, err := filepath.Glob(filepath.Join(c.home, ".claude", "projects", "*", id+".jsonl"))
	if err != nil {
		return err
	}
	if len(matches) != 1 {
		return fmt.Errorf("continue: found %d claude session files for %s", len(matches), id)
	}
	source := filepath.Dir(matches[0])
	target := ClaudeProjectDir(c.home, dir)
	if source == target {
		return nil
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}

	names := []string{id + ".jsonl"}
	if info, err := os.Stat(filepath.Join(source, id)); err == nil && info.IsDir() {
		names = append(names, id)
	}
	for _, name := range names {
		if _, err := os.Lstat(filepath.Join(target, name)); err == nil {
			return fmt.Errorf("continue: %s already exists", filepath.Join(target, name))
		}
	}
	for _, name := range names {
		if err := os.Rename(filepath.Join(source, name), filepath.Join(target, name)); err != nil {
			return err
		}
	}
	return nil
}

func execRunner(ctx context.Context, args ...string) ([]byte, error) {
	if len(args) == 0 {
		return nil, errors.New("no command given")
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, errors.New(msg)
		}
		return nil, err
	}
	return out, nil
}
