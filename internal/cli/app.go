package cli

import (
	"errors"
	"slices"
	"time"

	"bnema.dev/dft/internal/store"
)

// printer shows lists to the user.
type printer interface {
	// Day prints one list with its tasks.
	Day(day store.Day) error
	// Overview prints today's list, unless it is empty, and the previous ones.
	Overview(today store.Day, previous []store.Day) error
	// Reminder prints what is left to do today and in the pending lists, which
	// all have unfinished tasks.
	Reminder(today store.Day, pending []store.Day) error
}

// app holds what the actions need.
type app struct {
	store   *store.Store
	today   time.Time
	history int
	view    printer
}

func (a app) add(args []string) error {
	tasks := splitTasks(args)
	if len(tasks) == 0 {
		return errors.New("nothing to add")
	}
	if err := a.store.Add(a.today, tasks); err != nil {
		return err
	}
	return a.showToday()
}

func (a app) toggle(args []string) error {
	list, numbers, err := parseTaskRefs(args)
	if err != nil {
		return err
	}
	if list == todayList {
		if err := a.store.Toggle(a.today, numbers); err != nil {
			return err
		}
		return a.showToday()
	}
	day, err := a.store.ByID(list)
	if err != nil {
		return err
	}
	if err := a.store.Toggle(day.Date, numbers); err != nil {
		return err
	}
	if day, err = a.store.Load(day); err != nil {
		return err
	}
	return a.view.Day(day)
}

func (a app) list(args []string) error {
	switch len(args) {
	case 0:
		today, previous, err := a.store.Recent(a.today, a.history)
		if err != nil {
			return err
		}
		return a.view.Overview(today, previous)
	case 1:
		id, err := parseListID(args[0])
		if err != nil {
			return err
		}
		day, err := a.store.ByID(id)
		if err != nil {
			return err
		}
		return a.view.Day(day)
	default:
		return errors.New("one list ID at a time")
	}
}

// remind shows what is left to do. It stays silent when all is done, so that it
// can run each time a shell opens.
func (a app) remind() error {
	today, previous, err := a.store.Recent(a.today, a.history)
	if err != nil {
		return err
	}
	pending := slices.DeleteFunc(previous, func(d store.Day) bool { return d.Left() == 0 })
	return a.view.Reminder(today, pending)
}

func (a app) showToday() error {
	day, err := a.store.ByDate(a.today)
	if err != nil {
		return err
	}
	return a.view.Day(day)
}
