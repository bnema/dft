package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

var today = time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local)

func TestConcurrentAddsKeepEveryTask(t *testing.T) {
	dir := t.TempDir()
	const writers = 20
	var wg sync.WaitGroup
	for i := range writers {
		wg.Go(func() {
			if err := New(dir).Add(today, []string{fmt.Sprint(i)}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	day, err := New(dir).ByDate(today)
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Tasks) != writers {
		t.Fatalf("got %d tasks, want %d", len(day.Tasks), writers)
	}
}

func TestToggleKeepsHandWrittenLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "2026-12-22.md")
	if err := os.WriteFile(path, []byte("# Notes\n\n- [ ] a\nfree text\n- [X] b\n- [x] c\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := New(dir).Toggle(today, []int{1, 2, 2, 3}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "# Notes\n\n- [x] a\nfree text\n- [ ] b\n- [ ] c\n"; string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestToggleUnknownNumberChangesNothing(t *testing.T) {
	s := New(t.TempDir())
	if err := s.Add(today, []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Toggle(today, []int{1, 2}); err == nil {
		t.Fatal("want an error")
	}
	day, err := s.ByDate(today)
	if err != nil {
		t.Fatal(err)
	}
	if day.Done() != 0 {
		t.Fatal("task 1 was checked")
	}
}
