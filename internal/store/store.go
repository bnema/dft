// Package store keeps one Markdown task list per day.
package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"bnema.dev/kvconf"
)

const (
	dateLayout = "2006-01-02"
	fileExt    = ".md"
	lockName   = ".lock"
	openMark   = "- [ ] "
	doneMark   = "- [x] "
	doneMarkUp = "- [X] " // also valid Markdown, in lists edited by hand

	dirPerm  = 0o700
	filePerm = 0o600
)

// ErrNoList reports an ID that matches no list.
var ErrNoList = errors.New("no such list")

// Task is one thing to do.
type Task struct {
	Text string
	Done bool
}

// Day is the list of one day. ID is its rank among all lists, the oldest being
// 1. It is 0 when the day has no list yet.
type Day struct {
	ID    int
	Date  time.Time
	Tasks []Task
}

// Done counts the finished tasks.
func (d Day) Done() int {
	n := 0
	for _, t := range d.Tasks {
		if t.Done {
			n++
		}
	}
	return n
}

// Left counts the unfinished tasks.
func (d Day) Left() int {
	return len(d.Tasks) - d.Done()
}

// Store reads and writes the lists of a directory.
type Store struct {
	dir string
}

// New returns a store on dir, which is created by the first write.
func New(dir string) *Store {
	return &Store{dir: dir}
}

// Days returns every list from the oldest to the newest, without its tasks.
func (s *Store) Days() ([]Day, error) {
	entries, err := os.ReadDir(s.dir) // sorted by name, so by date
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read lists: %w", err)
	}
	var days []Day
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), fileExt)
		if !ok || e.IsDir() {
			continue
		}
		date, err := time.Parse(dateLayout, name)
		if err != nil {
			continue
		}
		days = append(days, Day{ID: len(days) + 1, Date: date})
	}
	return days, nil
}

// Load returns day with its tasks.
func (s *Store) Load(day Day) (Day, error) {
	lines, err := s.readLines(day.Date)
	if err != nil {
		return Day{}, err
	}
	day.Tasks = nil
	for _, line := range lines {
		if t, ok := parseTask(line); ok {
			day.Tasks = append(day.Tasks, t)
		}
	}
	return day, nil
}

// ByDate returns the list of date, empty when there is none.
func (s *Store) ByDate(date time.Time) (Day, error) {
	days, err := s.Days()
	if err != nil {
		return Day{}, err
	}
	for _, d := range days {
		if d.Date.Format(dateLayout) == date.Format(dateLayout) {
			return s.Load(d)
		}
	}
	return Day{Date: date}, nil
}

// ByID returns the list with this ID, or ErrNoList.
func (s *Store) ByID(id int) (Day, error) {
	days, err := s.Days()
	if err != nil {
		return Day{}, err
	}
	if id < 1 || id > len(days) {
		return Day{}, fmt.Errorf("%w: %d", ErrNoList, id)
	}
	return s.Load(days[id-1])
}

// Latest returns the list with the highest ID. It fails when there is no list.
func (s *Store) Latest() (Day, error) {
	days, err := s.Days()
	if err != nil {
		return Day{}, err
	}
	if len(days) == 0 {
		return Day{}, errors.New("no list yet")
	}
	return s.Load(days[len(days)-1])
}

// Recent returns the list of today, empty when there is none, and up to limit
// lists before it, the newest first.
func (s *Store) Recent(today time.Time, limit int) (current Day, previous []Day, err error) {
	days, err := s.Days()
	if err != nil {
		return Day{}, nil, err
	}
	current = Day{Date: today}
	date := today.Format(dateLayout)
	for _, day := range slices.Backward(days) {
		dayDate := day.Date.Format(dateLayout)
		if dayDate > date {
			continue
		}
		if dayDate < date && len(previous) >= limit {
			break
		}
		if day, err = s.Load(day); err != nil {
			return Day{}, nil, err
		}
		if dayDate == date {
			current = day
		} else {
			previous = append(previous, day)
		}
	}
	return current, previous, nil
}

// Add appends tasks to the list of date.
func (s *Store) Add(date time.Time, texts []string) error {
	return s.update(date, func(lines []string) ([]string, error) {
		for _, text := range texts {
			lines = append(lines, openMark+text)
		}
		return lines, nil
	})
}

// Toggle checks or unchecks tasks of date, numbered from 1. An unknown number
// is an error and changes nothing.
func (s *Store) Toggle(date time.Time, numbers []int) error {
	return s.update(date, func(lines []string) ([]string, error) {
		var taskLines []int
		for i, line := range lines {
			if _, ok := parseTask(line); ok {
				taskLines = append(taskLines, i)
			}
		}
		seen := make(map[int]bool, len(numbers))
		for _, n := range numbers {
			if n < 1 || n > len(taskLines) {
				return nil, fmt.Errorf("no task %d in this list", n)
			}
			if seen[n] {
				continue
			}
			seen[n] = true
			i := taskLines[n-1]
			t, _ := parseTask(lines[i])
			mark := doneMark
			if t.Done {
				mark = openMark
			}
			lines[i] = mark + t.Text
		}
		return lines, nil
	})
}

// update rewrites the file of date under a lock, so that two shells never lose
// each other's changes. Lines that are not tasks are kept, except trailing blank
// ones.
func (s *Store) update(date time.Time, edit func([]string) ([]string, error)) error {
	if err := os.MkdirAll(s.dir, dirPerm); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	lock, err := os.OpenFile(filepath.Join(s.dir, lockName), os.O_CREATE|os.O_RDWR, filePerm)
	if err != nil {
		return fmt.Errorf("open lock: %w", err)
	}
	defer func() { _ = lock.Close() }() // closing releases the lock
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("lock lists: %w", err)
	}

	lines, err := s.readLines(date)
	if err != nil {
		return err
	}
	if lines, err = edit(lines); err != nil {
		return err
	}
	data := []byte(strings.Join(lines, "\n") + "\n")
	if err := kvconf.WriteFile(s.path(date), data, filePerm); err != nil {
		return fmt.Errorf("write list: %w", err)
	}
	return nil
}

func (s *Store) readLines(date time.Time) ([]string, error) {
	data, err := os.ReadFile(s.path(date))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read list: %w", err)
	}
	text := strings.TrimRight(string(data), "\r\n")
	if text == "" {
		return nil, nil
	}
	return strings.Split(text, "\n"), nil
}

func (s *Store) path(date time.Time) string {
	return filepath.Join(s.dir, date.Format(dateLayout)+fileExt)
}

func parseTask(line string) (Task, bool) {
	line = strings.TrimRight(line, "\r")
	if text, ok := strings.CutPrefix(line, openMark); ok {
		return Task{Text: text}, true
	}
	for _, mark := range []string{doneMark, doneMarkUp} {
		if text, ok := strings.CutPrefix(line, mark); ok {
			return Task{Text: text, Done: true}, true
		}
	}
	return Task{}, false
}
