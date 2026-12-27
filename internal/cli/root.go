// Package cli is the command line of dft.
package cli

import (
	"runtime/debug"
	"time"

	"github.com/spf13/cobra"

	"bnema.dev/dft/internal/config"
	"bnema.dev/dft/internal/store"
	"bnema.dev/dft/internal/view"
)

const jsonFlag = "json"

const examples = `  dft buy bread              add a task
  dft buy milk, call mom     add two tasks
  dft                        show what is left to do, or nothing when all is done
  dft -d 1                   check task 1 of the latest list, or uncheck it
  dft -d 1,3                 same with tasks 1 and 3
  dft -d 1 12                check task 1 of list 12 (no #: it starts a shell comment)
  dft -d 1,3 12              check tasks 1 and 3 of list 12
  dft -l                     show today's list and the previous ones
  dft -l 12                  show list 12
  dft -l --json              print the lists as JSON`

type options struct {
	list, done, json bool
}

// NewCommand builds the only command. Actions are flags, not subcommands, so
// that no sentence can be mistaken for a command. now tells which day it is.
func NewCommand(now func() time.Time) *cobra.Command {
	var opts options
	cmd := &cobra.Command{
		Use:               "dft [task, another task]",
		Short:             "Don't Forget This: a small to-do list for each day",
		Example:           examples,
		Args:              cobra.ArbitraryArgs,
		Version:           version(),
		SilenceUsage:      true,
		SilenceErrors:     true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, opts, args, now())
		},
	}
	flags := cmd.Flags()
	flags.BoolVarP(&opts.list, "list", "l", false, "show today's list and the previous ones, or the list with this ID")
	flags.BoolVarP(&opts.done, "done", "d", false, "check or uncheck tasks: -d TASKS [LIST_ID], latest list by default")
	flags.BoolVar(&opts.json, jsonFlag, false, "print lists as JSON; put it before the text of a new task")
	flags.SetInterspersed(false) // a dash inside a sentence is not a flag
	cmd.MarkFlagsMutuallyExclusive("list", "done")
	return cmd
}

func run(cmd *cobra.Command, opts options, args []string, today time.Time) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if opts.list || opts.done { // their arguments are not a sentence: accept the flag last
		var found bool
		args, found = cutArg(args, "--"+jsonFlag)
		opts.json = opts.json || found
	}
	a := app{
		store:   store.New(string(cfg.Dir)),
		today:   today,
		history: cfg.History,
		view:    view.Text{W: cmd.OutOrStdout()},
	}
	if opts.json {
		a.view = view.JSON{W: cmd.OutOrStdout()}
	}
	switch {
	case opts.done:
		return a.toggle(args)
	case opts.list:
		return a.list(args)
	case len(args) > 0:
		return a.add(args)
	default:
		return a.remind()
	}
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "dev"
}
