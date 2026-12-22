package main

import (
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"bnema.dev/dft/internal/store"
)

const (
	separator     = ";"
	listSeparator = ":" // between a list ID and a task number
	jsonFlag      = "json"
)

// app holds what a command needs to run.
type app struct {
	store   *store.Store
	today   time.Time
	history int
	json    bool
	out     io.Writer
}

// newRootCmd builds the only command. Actions are flags, not subcommands, so
// that no sentence can be mistaken for a command.
func newRootCmd(now func() time.Time) *cobra.Command {
	var list, done, asJSON bool
	cmd := &cobra.Command{
		Use:   "dft [task; another task]",
		Short: "Don't Forget This: a small to-do list for each day",
		Example: `  dft buy bread              add a task
  dft "buy milk; call mom"   add two tasks (the quotes protect ; from the shell)
  dft                        show what is left to do, or nothing when all is done
  dft -d 1 3                 check tasks 1 and 3, or uncheck them
  dft -d 12:2                check task 2 of list 12
  dft -l                     show today's list and the previous ones
  dft -l 12                  show list 12
  dft -l --json              print the lists as JSON`,
		Args:              cobra.ArbitraryArgs,
		Version:           version(),
		SilenceUsage:      true,
		SilenceErrors:     true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			if list || done { // their arguments are not a sentence: accept the flag last
				if i := slices.Index(args, "--"+jsonFlag); i >= 0 {
					asJSON = true
					args = slices.Delete(args, i, i+1)
				}
			}
			a := app{
				store:   store.New(string(cfg.Dir)),
				today:   now(),
				history: cfg.History,
				json:    asJSON,
				out:     cmd.OutOrStdout(),
			}
			switch {
			case done:
				return a.toggle(args)
			case list:
				return a.list(args)
			case len(args) > 0:
				return a.add(args)
			default:
				return a.remind()
			}
		},
	}
	flags := cmd.Flags()
	flags.BoolVarP(&list, "list", "l", false, "show today's list and the previous ones, or the list with this ID")
	flags.BoolVarP(&done, "done", "d", false, "check tasks by number, or uncheck them")
	flags.BoolVar(&asJSON, jsonFlag, false, "print lists as JSON; put it before the text of a new task")
	flags.SetInterspersed(false) // a dash inside a sentence is not a flag
	cmd.MarkFlagsMutuallyExclusive("list", "done")
	return cmd
}

func (a app) add(args []string) error {
	tasks := splitTasks(strings.Join(args, " "))
	if len(tasks) == 0 {
		return errors.New("nothing to add")
	}
	if err := a.store.Add(a.today, tasks); err != nil {
		return err
	}
	return a.showToday()
}

func (a app) toggle(args []string) error {
	if len(args) == 0 {
		return errors.New("which task? example: dft -d 1")
	}
	numbers := make([]int, 0, len(args))
	var list string // empty for today
	for i, arg := range args {
		id, number, ok := strings.Cut(arg, listSeparator)
		if !ok {
			id, number = "", arg
		}
		n, err := strconv.Atoi(number)
		if err != nil || (ok && id == "") {
			return fmt.Errorf("%q is not a task number", arg)
		}
		if i > 0 && id != list {
			return errors.New("check tasks of one list at a time")
		}
		list = id
		numbers = append(numbers, n)
	}
	if list == "" {
		if err := a.store.Toggle(a.today, numbers); err != nil {
			return err
		}
		return a.showToday()
	}
	day, err := a.dayByID(list)
	if err != nil {
		return err
	}
	if err := a.store.Toggle(day.Date, numbers); err != nil {
		return err
	}
	if day, err = a.store.Load(day); err != nil {
		return err
	}
	return a.show(day)
}

func (a app) dayByID(arg string) (store.Day, error) {
	id, err := strconv.Atoi(strings.TrimPrefix(arg, "#"))
	if err != nil {
		return store.Day{}, fmt.Errorf("%q is not a list ID", arg)
	}
	return a.store.ByID(id)
}

func (a app) list(args []string) error {
	switch len(args) {
	case 0:
		return a.listAll()
	case 1:
		day, err := a.dayByID(args[0])
		if err != nil {
			return err
		}
		return a.show(day)
	default:
		return errors.New("one list ID at a time")
	}
}

func (a app) listAll() error {
	today, previous, err := a.load()
	if err != nil {
		return err
	}
	if a.json {
		if len(today.Tasks) > 0 {
			previous = slices.Insert(previous, 0, today)
		}
		return printJSON(a.out, previous)
	}
	if len(today.Tasks) > 0 {
		if err := printDay(a.out, today); err != nil {
			return err
		}
	}
	for _, day := range previous {
		if err := printSummary(a.out, day); err != nil {
			return err
		}
	}
	return nil
}

// remind prints today's list while something is left to do in it, then where
// the previous lists have unfinished tasks. It stays silent when all is done,
// so that it can run each time a shell opens. As JSON, it prints every list
// with unfinished tasks.
func (a app) remind() error {
	today, previous, err := a.load()
	if err != nil {
		return err
	}
	pending := slices.DeleteFunc(previous, func(d store.Day) bool { return d.Left() == 0 })
	if a.json {
		if today.Left() > 0 {
			pending = slices.Insert(pending, 0, today)
		}
		return printJSON(a.out, pending)
	}
	if today.Left() > 0 {
		if err := printDay(a.out, today); err != nil {
			return err
		}
	}
	return printPending(a.out, pending)
}

func (a app) showToday() error {
	day, err := a.store.ByDate(a.today)
	if err != nil {
		return err
	}
	return a.show(day)
}

func (a app) show(day store.Day) error {
	if a.json {
		return printJSON(a.out, []store.Day{day})
	}
	return printDay(a.out, day)
}

// load returns today's list, empty when there is none, and the previous ones.
func (a app) load() (today store.Day, previous []store.Day, err error) {
	if today, err = a.store.ByDate(a.today); err != nil {
		return store.Day{}, nil, err
	}
	previous, err = a.previousDays()
	return today, previous, err
}

// previousDays returns the last lists before today's, the newest first. The
// history setting bounds their number.
func (a app) previousDays() ([]store.Day, error) {
	days, err := a.store.Days()
	if err != nil {
		return nil, err
	}
	today := a.today.Format(time.DateOnly)
	var previous []store.Day
	for i := len(days) - 1; i >= 0 && len(previous) < a.history; i-- {
		if days[i].Date.Format(time.DateOnly) >= today {
			continue
		}
		day, err := a.store.Load(days[i])
		if err != nil {
			return nil, err
		}
		previous = append(previous, day)
	}
	return previous, nil
}

// splitTasks cuts text on the separator and drops empty tasks and extra spaces.
func splitTasks(text string) []string {
	var tasks []string
	for part := range strings.SplitSeq(text, separator) {
		if task := strings.Join(strings.Fields(part), " "); task != "" {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}
