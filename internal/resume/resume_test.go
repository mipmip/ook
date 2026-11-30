package resume

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mipmip/atuin-threads-tui/internal/atuin"
)

type call struct {
	args []string
}

type fakeRunner struct {
	calls   []call
	outputs [][]byte
	errs    []error
}

func (f *fakeRunner) run(_ context.Context, args ...string) ([]byte, error) {
	i := len(f.calls)
	f.calls = append(f.calls, call{args: args})
	var out []byte
	var err error
	if i < len(f.outputs) {
		out = f.outputs[i]
	}
	if i < len(f.errs) {
		err = f.errs[i]
	}
	return out, err
}

func allFound(string) (string, error) { return "/bin/x", nil }

func newTest(t *testing.T, f *fakeRunner) (*Continuer, string) {
	t.Helper()
	home := t.TempDir()
	return New(WithRunner(f.run), WithLookPath(allFound), WithHome(home)), home
}

func TestSupported(t *testing.T) {
	for _, h := range []string{"claude-code", "codex", "opencode"} {
		if !Supported(h) {
			t.Errorf("%s should be supported", h)
		}
	}
	if Supported("amp") {
		t.Error("amp should not be supported")
	}
}

func TestCheckUnsupported(t *testing.T) {
	c, _ := newTest(t, &fakeRunner{})
	err := c.Check(atuin.Thread{Harness: "amp"})
	if err == nil || err.Error() != "continue: amp is not supported" {
		t.Fatalf("got %v", err)
	}
}

func TestCheckMissingBinary(t *testing.T) {
	c := New(WithLookPath(func(name string) (string, error) {
		if name == "claude" {
			return "", errors.New("not found")
		}
		return "/bin/" + name, nil
	}))
	err := c.Check(atuin.Thread{Harness: "claude-code"})
	var missing MissingBinaryError
	if !errors.As(err, &missing) || missing.Binary != "claude" {
		t.Fatalf("got %v", err)
	}
	if err.Error() != "continue: claude not found on PATH" {
		t.Fatalf("got %q", err.Error())
	}
}

func TestPrepareMissingBinaryRunsNothing(t *testing.T) {
	f := &fakeRunner{}
	c := New(WithRunner(f.run), WithLookPath(func(string) (string, error) { return "", errors.New("no") }))
	if _, err := c.Prepare(context.Background(), atuin.Thread{Harness: "opencode"}, "/new"); err == nil {
		t.Fatal("want error")
	}
	if len(f.calls) != 0 {
		t.Fatalf("ran %v", f.calls)
	}
}

func TestPrepareCodex(t *testing.T) {
	f := &fakeRunner{}
	c, _ := newTest(t, f)
	cmd, err := c.Prepare(context.Background(), atuin.Thread{Harness: "codex", SessionID: "019a-uuid"}, "/new/proj")
	if err != nil {
		t.Fatal(err)
	}
	want := Command{Dir: "/new/proj", Args: []string{"codex", "fork", "019a-uuid", "-C", "/new/proj"}}
	if !reflect.DeepEqual(cmd, want) {
		t.Fatalf("got %+v", cmd)
	}
	if len(f.calls) != 0 {
		t.Fatalf("codex needs no preparation, ran %v", f.calls)
	}
}

func TestPrepareOpencode(t *testing.T) {
	f := &fakeRunner{outputs: [][]byte{[]byte(`{"data":{"id":"ses_new","title":"x"}}`), nil}}
	c, _ := newTest(t, f)
	cmd, err := c.Prepare(context.Background(), atuin.Thread{Harness: "opencode", SessionID: "ses_old"}, "/new/proj")
	if err != nil {
		t.Fatal(err)
	}
	wantCalls := [][]string{
		{"opencode", "api", "POST", "/api/session/ses_old/fork", "-d", "{}"},
		{"opencode", "api", "POST", "/api/session/ses_new/move", "-d", `{"directory":"/new/proj"}`},
	}
	if len(f.calls) != 2 {
		t.Fatalf("calls %v", f.calls)
	}
	for i, w := range wantCalls {
		if !reflect.DeepEqual(f.calls[i].args, w) {
			t.Errorf("call %d = %v, want %v", i, f.calls[i].args, w)
		}
	}
	want := Command{Dir: "/new/proj", Args: []string{"opencode", "--session", "ses_new"}}
	if !reflect.DeepEqual(cmd, want) {
		t.Fatalf("got %+v", cmd)
	}
}

func TestPrepareOpencodeMalformed(t *testing.T) {
	f := &fakeRunner{outputs: [][]byte{[]byte("oops")}}
	c, _ := newTest(t, f)
	_, err := c.Prepare(context.Background(), atuin.Thread{Harness: "opencode", SessionID: "ses_old"}, "/new")
	if err == nil || !strings.Contains(err.Error(), "no session id") {
		t.Fatalf("got %v", err)
	}
	if len(f.calls) != 1 {
		t.Fatalf("move must not run, calls %v", f.calls)
	}
}

func TestPrepareOpencodeForkFails(t *testing.T) {
	f := &fakeRunner{errs: []error{errors.New("server not running")}}
	c, _ := newTest(t, f)
	_, err := c.Prepare(context.Background(), atuin.Thread{Harness: "opencode", SessionID: "ses_old"}, "/new")
	want := "continue: opencode api POST /api/session/ses_old/fork -d {}: server not running"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v", err)
	}
	var step StepError
	if !errors.As(err, &step) || errors.Unwrap(step) == nil {
		t.Fatalf("want StepError, got %T", err)
	}
}

func TestPrepareOpencodeMoveFails(t *testing.T) {
	f := &fakeRunner{
		outputs: [][]byte{[]byte(`{"data":{"id":"ses_new"}}`)},
		errs:    []error{nil, errors.New("HTTP 404 Not Found")},
	}
	c, _ := newTest(t, f)
	_, err := c.Prepare(context.Background(), atuin.Thread{Harness: "opencode", SessionID: "ses_old"}, "/new")
	if err == nil || !strings.Contains(err.Error(), "/move") || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("got %v", err)
	}
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestClaudeProjectDir(t *testing.T) {
	got := ClaudeProjectDir("/h", "/home/pim/gh.mipmip/atuin-threads-tui")
	if got != "/h/.claude/projects/-home-pim-gh-mipmip-atuin-threads-tui" {
		t.Fatalf("got %s", got)
	}
}

func TestPrepareClaudeMoves(t *testing.T) {
	f := &fakeRunner{outputs: [][]byte{[]byte("cd -- /old/proj && claude --resume new-id\n")}}
	c, home := newTest(t, f)
	old := ClaudeProjectDir(home, "/old/proj")
	writeFile(t, filepath.Join(old, "new-id.jsonl"))
	writeFile(t, filepath.Join(old, "new-id", "subagents", "a.jsonl"))
	writeFile(t, filepath.Join(old, "orig-id.jsonl"))

	cmd, err := c.Prepare(context.Background(), atuin.Thread{Harness: "claude-code", AtuinID: "01abc", CWD: "/old/proj"}, "/new/proj")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.calls[0].args, []string{"atuin", "threads", "resume", "--fork", "--print", "01abc"}) {
		t.Fatalf("fork call %v", f.calls[0].args)
	}
	target := ClaudeProjectDir(home, "/new/proj")
	if !exists(filepath.Join(target, "new-id.jsonl")) || !exists(filepath.Join(target, "new-id", "subagents", "a.jsonl")) {
		t.Fatal("new session not moved")
	}
	if exists(filepath.Join(old, "new-id.jsonl")) {
		t.Fatal("fork left behind")
	}
	if !exists(filepath.Join(old, "orig-id.jsonl")) {
		t.Fatal("original must stay")
	}
	want := Command{Dir: "/new/proj", Args: []string{"claude", "--resume", "new-id"}}
	if !reflect.DeepEqual(cmd, want) {
		t.Fatalf("got %+v", cmd)
	}
}

func TestPrepareClaudeSameFolder(t *testing.T) {
	f := &fakeRunner{outputs: [][]byte{[]byte("cd -- /p && claude --resume new-id")}}
	c, home := newTest(t, f)
	dir := ClaudeProjectDir(home, "/p")
	writeFile(t, filepath.Join(dir, "new-id.jsonl"))

	if _, err := c.Prepare(context.Background(), atuin.Thread{Harness: "claude-code", AtuinID: "x"}, "/p"); err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(dir, "new-id.jsonl")) {
		t.Fatal("file must stay in place")
	}
}

func TestPrepareClaudeUnparseable(t *testing.T) {
	f := &fakeRunner{outputs: [][]byte{[]byte("something else")}}
	c, _ := newTest(t, f)
	_, err := c.Prepare(context.Background(), atuin.Thread{Harness: "claude-code", AtuinID: "x"}, "/p")
	if err == nil || !strings.Contains(err.Error(), "no session id in \"something else\"") {
		t.Fatalf("got %v", err)
	}
}

func TestPrepareClaudeForkFails(t *testing.T) {
	f := &fakeRunner{errs: []error{errors.New("no single thread has the id")}}
	c, _ := newTest(t, f)
	_, err := c.Prepare(context.Background(), atuin.Thread{Harness: "claude-code", AtuinID: "x"}, "/p")
	if err == nil || !strings.Contains(err.Error(), "atuin threads resume --fork --print x: no single thread") {
		t.Fatalf("got %v", err)
	}
}

func TestPrepareClaudeFileMissing(t *testing.T) {
	f := &fakeRunner{outputs: [][]byte{[]byte("claude --resume gone")}}
	c, _ := newTest(t, f)
	_, err := c.Prepare(context.Background(), atuin.Thread{Harness: "claude-code", AtuinID: "x"}, "/p")
	if err == nil || !strings.Contains(err.Error(), "found 0 claude session files for gone") {
		t.Fatalf("got %v", err)
	}
}

func TestPrepareClaudeTargetExists(t *testing.T) {
	f := &fakeRunner{outputs: [][]byte{[]byte("claude --resume dup")}}
	c, home := newTest(t, f)
	writeFile(t, filepath.Join(ClaudeProjectDir(home, "/old"), "dup.jsonl"))
	writeFile(t, filepath.Join(ClaudeProjectDir(home, "/old"), "dup", "a"))
	writeFile(t, filepath.Join(ClaudeProjectDir(home, "/new"), "dup", "b"))
	_, err := c.Prepare(context.Background(), atuin.Thread{Harness: "claude-code", AtuinID: "x"}, "/new")
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("got %v", err)
	}
	if !exists(filepath.Join(ClaudeProjectDir(home, "/old"), "dup.jsonl")) {
		t.Fatal("source must stay when the target exists")
	}
}

func TestResumedID(t *testing.T) {
	cases := map[string]string{
		"cd -- /a && claude --resume abc\n": "abc",
		"claude --resume":                   "",
		"":                                  "",
	}
	for in, want := range cases {
		got, ok := resumedID(in)
		if got != want || ok != (want != "") {
			t.Errorf("resumedID(%q) = %q, %v", in, got, ok)
		}
	}
}

func TestExecRunner(t *testing.T) {
	out, err := execRunner(context.Background(), "sh", "-c", "printf ok")
	if err != nil || string(out) != "ok" {
		t.Fatalf("got %q, %v", out, err)
	}
	if _, err := execRunner(context.Background(), "sh", "-c", "echo boom >&2; exit 3"); err == nil || err.Error() != "boom" {
		t.Fatalf("got %v", err)
	}
	if _, err := execRunner(context.Background(), "sh", "-c", "exit 3"); err == nil {
		t.Fatal("want error")
	}
	if _, err := execRunner(context.Background()); err == nil {
		t.Fatal("want error")
	}
}
