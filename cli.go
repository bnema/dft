package main

import (
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"bnema.dev/dft/internal/store"
)

const separator = ";"

// app holds what a command needs to run.
type app struct {
	store   *store.Store
	today   time.Time
	history int
	out     io.Writer
}

// newRootCmd builds the only command. Actions are flags, not subcommands, so
// that no sentence can be mistaken for a command.
func newRootCmd(now func() time.Time) *cobra.Command {
	var list, done bool
	cmd := &cobra.Command{
		Use:   "dft [task; another task]",
		Short: "Don't Forget This: a small to-do list for each day",
		Example: `  dft buy bread              add a task
  dft "buy milk; call mom"   add two tasks (the quotes protect ; from the shell)
  dft                        show today's list, or nothing when all is done
  dft -d 1 3                 check tasks 1 and 3, or uncheck them
  dft -l                     show today's list and the previous ones
  dft -l 12                  show list 12`,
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
			a := app{
				store:   store.New(string(cfg.Dir)),
				today:   now(),
				history: cfg.History,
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
	for _, arg := range args {
		n, err := strconv.Atoi(arg)
		if err != nil {
			return fmt.Errorf("%q is not a task number", arg)
		}
		numbers = append(numbers, n)
	}
	if err := a.store.Toggle(a.today, numbers); err != nil {
		return err
	}
	return a.showToday()
}

func (a app) list(args []string) error {
	switch len(args) {
	case 0:
		if err := a.showToday(); err != nil {
			return err
		}
		return a.showHistory()
	case 1:
		id, err := strconv.Atoi(strings.TrimPrefix(args[0], "#"))
		if err != nil {
			return fmt.Errorf("%q is not a list ID", args[0])
		}
		day, err := a.store.ByID(id)
		if err != nil {
			return err
		}
		return printDay(a.out, day)
	default:
		return errors.New("one list ID at a time")
	}
}

// remind prints today's list while something is left to do. It stays silent
// otherwise, so that it can run each time a shell opens.
func (a app) remind() error {
	day, err := a.store.ByDate(a.today)
	if err != nil || day.Done() == len(day.Tasks) {
		return err
	}
	return printDay(a.out, day)
}

func (a app) showToday() error {
	day, err := a.store.ByDate(a.today)
	if err != nil || len(day.Tasks) == 0 {
		return err
	}
	return printDay(a.out, day)
}

func (a app) showHistory() error {
	days, err := a.store.Days()
	if err != nil {
		return err
	}
	today := a.today.Format(time.DateOnly)
	shown := 0
	for i := len(days) - 1; i >= 0 && shown < a.history; i-- {
		if days[i].Date.Format(time.DateOnly) == today {
			continue
		}
		day, err := a.store.Load(days[i])
		if err != nil {
			return err
		}
		if err := printSummary(a.out, day); err != nil {
			return err
		}
		shown++
	}
	return nil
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
