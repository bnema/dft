package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fatih/color"
)

type harness struct {
	t   *testing.T
	now time.Time
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	color.NoColor = true
	return &harness{t: t, now: time.Date(2026, 12, 21, 23, 59, 0, 0, time.Local)}
}

func (c *harness) run(args ...string) (string, error) {
	c.t.Helper()
	var out bytes.Buffer
	cmd := NewCommand(func() time.Time { return c.now })
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{}, args...)) // nil would mean os.Args
	err := cmd.Execute()
	return out.String(), err
}

func (c *harness) want(want string, args ...string) {
	c.t.Helper()
	got, err := c.run(args...)
	if err != nil {
		c.t.Fatalf("dft %q: %v", args, err)
	}
	if got != want {
		c.t.Fatalf("dft %q:\ngot:\n%s\nwant:\n%s", args, got, want)
	}
}

func TestDailyFlow(t *testing.T) {
	c := newHarness(t)
	c.want("")
	c.want("", "-l")
	c.want("Mon 21 Dec 2026  #1\n  1 ○ buy bread\n", "buy", "bread")
	c.want("Mon 21 Dec 2026  #1\n  1 ○ buy bread\n  2 ○ buy milk\n  3 ○ eat\n", "buy milk ,, eat,")
	c.want("Mon 21 Dec 2026  #1\n  1 ✓ buy bread\n  2 ○ buy milk\n  3 ✓ eat\n", "-d", "1,3")
	c.want("Mon 21 Dec 2026  #1\n  1 ○ buy bread\n  2 ○ buy milk\n  3 ✓ eat\n", "-d", "1")

	c.now = c.now.Add(2 * time.Minute) // past midnight: a new list
	c.want("Mon 21 Dec 2026  #1\n  1 ○ buy bread\n  2 ○ buy milk\n")
	c.want("#1   Mon 21 Dec 2026  1/3 done\n", "-l")
	c.want("Tue 22 Dec 2026  #2\n  1 ○ call mom\n", "call mom")
	c.want("Tue 22 Dec 2026  #2\n  1 ○ call mom\n#1   Mon 21 Dec 2026  1/3 done\n", "-l")
	c.want("Mon 21 Dec 2026  #1\n  1 ○ buy bread\n  2 ○ buy milk\n  3 ✓ eat\n", "-l", "1")
}

func TestReminderIsSilentWhenAllIsDone(t *testing.T) {
	c := newHarness(t)
	c.want("Mon 21 Dec 2026  #1\n  1 ○ a\n", "a")
	c.want("Mon 21 Dec 2026  #1\n  1 ✓ a\n", "-d", "1")
	c.want("")
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("unexpected write") }

func TestNothingToShowWritesNothing(t *testing.T) {
	c := newHarness(t)
	for _, args := range [][]string{{}, {"-l"}} {
		cmd := NewCommand(func() time.Time { return c.now })
		cmd.SetOut(failingWriter{})
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			t.Errorf("dft %q: %v", args, err)
		}
	}
}

func TestPendingTasksOfPreviousDays(t *testing.T) {
	c := newHarness(t)
	c.want("Mon 21 Dec 2026  #1\n  1 ○ a\n  2 ○ b\n", "a,", "b")
	c.now = c.now.AddDate(0, 0, 1)
	c.want("Tue 22 Dec 2026  #2\n  1 ○ c\n", "c")
	c.now = c.now.AddDate(0, 0, 1)
	const (
		second = "Tue 22 Dec 2026  #2\n  1 ○ c\n"
		first  = "Mon 21 Dec 2026  #1\n  1 ○ a\n  2 ○ b\n"
	)
	c.want(second + first)
	c.want("Wed 23 Dec 2026  #3\n  1 ○ d\n", "d")
	c.want("Wed 23 Dec 2026  #3\n  1 ○ d\n" + second + first)

	for _, args := range [][]string{
		{"-d", "9", "1"}, {"-d", "1", "9"}, {"-d", "1", "0"}, {"-d", "1", "x"}, {"-d", "1,x"},
		{"-d", "1,"}, {"-d", ",1"}, {"-d", "1:1"}, {"-d", "1", "2", "3"},
	} {
		if _, err := c.run(args...); err == nil {
			t.Errorf("dft %q: want an error", args)
		}
	}
	c.want("Mon 21 Dec 2026  #1\n  1 ✓ a\n  2 ○ b\n", "-d", "1", "1")
	c.want("Wed 23 Dec 2026  #3\n  1 ○ d\n" + second + "Mon 21 Dec 2026  #1\n  2 ○ b\n") // b keeps its number
	c.want("Mon 21 Dec 2026  #1\n  1 ✓ a\n  2 ✓ b\n", "-d", "2", "1")
	c.want("Wed 23 Dec 2026  #3\n  1 ✓ d\n", "-d", "1")
	c.want(second)
	c.want("Tue 22 Dec 2026  #2\n  1 ✓ c\n", "-d", "1", "2")
	c.want("")
	c.want("Mon 21 Dec 2026  #1\n  1 ○ a\n  2 ○ b\n", "-d", "1,2", "#1")
}

func TestDoneTakesTheLatestListByDefault(t *testing.T) {
	c := newHarness(t)
	c.want("Mon 21 Dec 2026  #1\n  1 ○ a\n", "a")
	c.now = c.now.AddDate(0, 0, 1) // today has no list
	c.want("Mon 21 Dec 2026  #1\n  1 ✓ a\n", "-d", "1")
}

func TestHistoryLimitAndFutureLists(t *testing.T) {
	c := newHarness(t)
	writeConfig(t, "history = 1\n")
	start := c.now
	for i, text := range []string{"a", "b", "future"} {
		c.now = start.AddDate(0, 0, []int{0, 1, 5}[i])
		if _, err := c.run(text); err != nil {
			t.Fatal(err)
		}
	}
	c.now = start.AddDate(0, 0, 2)
	c.want("Tue 22 Dec 2026  #2\n  1 ○ b\n")
	c.want("#2   Tue 22 Dec 2026  0/1 done\n", "-l")
	c.want("Sat 26 Dec 2026  #3\n  1 ✓ future\n", "-d", "1") // the highest ID, even ahead of today
}

func TestJSON(t *testing.T) {
	c := newHarness(t)
	wantJSON := func(want string, args ...string) {
		t.Helper()
		out, err := c.run(args...)
		if err != nil {
			t.Fatalf("dft %q: %v", args, err)
		}
		var got bytes.Buffer
		if err := json.Compact(&got, []byte(out)); err != nil {
			t.Fatalf("dft %q: %v", args, err)
		}
		if got.String() != want {
			t.Fatalf("dft %q:\ngot  %s\nwant %s", args, &got, want)
		}
	}
	const (
		first  = `{"id":1,"date":"2026-12-21","tasks":[{"number":1,"text":"a & b","done":false},{"number":2,"text":"c","done":true}]}`
		second = `{"id":2,"date":"2026-12-22","tasks":[{"number":1,"text":"d","done":false}]}`
		closed = `{"id":2,"date":"2026-12-22","tasks":[{"number":1,"text":"d","done":true}]}`
	)
	wantJSON("[]", "--json")
	wantJSON("[]", "-l", "--json")
	c.want("Mon 21 Dec 2026  #1\n  1 ○ a & b\n  2 ○ c\n", "a & b, c")
	wantJSON("["+first+"]", "-d", "2", "--json")

	c.now = c.now.AddDate(0, 0, 1)
	wantJSON("["+second+"]", "--json", "d")
	wantJSON("["+second+","+first+"]", "--json")
	wantJSON("["+second+","+first+"]", "--json", "-l")
	wantJSON("["+first+"]", "-l", "1", "--json")
	wantJSON("["+closed+"]", "-d", "--json", "1")
	wantJSON("["+first+"]", "--json")
	wantJSON("["+closed+","+first+"]", "-l", "--json")
}

func TestSentencesAreNeverCommandsOrFlags(t *testing.T) {
	for _, args := range [][]string{
		{"help", "mom"},
		{"completion", "bash"},
		{"list", "gifts"},
		{"get", "-20%", "coupon", "-l"},
		{"document", "--json"},
	} {
		c := newHarness(t)
		want := "Mon 21 Dec 2026  #1\n  1 ○ "
		for i, a := range args {
			if i > 0 {
				want += " "
			}
			want += a
		}
		c.want(want+"\n", args...)
	}
}

func TestErrors(t *testing.T) {
	c := newHarness(t)
	for _, args := range [][]string{
		{" , "}, {"-d"}, {"-d", "x"}, {"-d", "1"}, {"-l", "x"}, {"-l", "7"}, {"-l", "0"}, {"-l", "1", "2"}, {"-l", "-d", "1"},
	} {
		if _, err := c.run(args...); err == nil {
			t.Errorf("dft %q: want an error", args)
		}
	}
	c.want("", "-l")
}

func writeConfig(t *testing.T, text string) {
	t.Helper()
	path := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "dft", "config")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidConfigWritesNothing(t *testing.T) {
	c := newHarness(t)
	writeConfig(t, "dir = notes/dft\n") // not absolute
	if _, err := c.run("a"); err == nil {
		t.Fatal("want an error")
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("XDG_DATA_HOME"), "dft")); !os.IsNotExist(err) {
		t.Fatalf("the default directory was used: %v", err)
	}
}

func TestConfig(t *testing.T) {
	c := newHarness(t)
	dir := t.TempDir()
	writeConfig(t, "dir = "+dir+"\nhistory = 0\n")
	c.want("Mon 21 Dec 2026  #1\n  1 ○ a\n", "a")
	if _, err := os.Stat(filepath.Join(dir, "2026-12-21.md")); err != nil {
		t.Fatal(err)
	}
	c.now = c.now.AddDate(0, 0, 1)
	c.want("", "-l")
	c.want("")
}
