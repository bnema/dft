package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/fatih/color"

	"bnema.dev/dft/internal/store"
)

const dayLayout = "Mon 2 Jan 2006"

// The color package drops colors by itself when stdout is not a terminal or
// NO_COLOR is set.
var (
	bold   = color.New(color.Bold).SprintFunc()
	faint  = color.New(color.Faint).SprintFunc()
	green  = color.New(color.FgGreen).SprintFunc()
	yellow = color.New(color.FgYellow).SprintFunc()
	struck = color.New(color.Faint, color.CrossedOut).SprintFunc()
)

func printDay(w io.Writer, day store.Day) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", bold(day.Date.Format(dayLayout)), faint(fmt.Sprintf("#%d", day.ID)))
	for i, t := range day.Tasks {
		number := faint(fmt.Sprintf("%3d", i+1))
		if t.Done {
			fmt.Fprintf(&b, "%s %s %s\n", number, green("✓"), struck(t.Text))
		} else {
			fmt.Fprintf(&b, "%s %s %s\n", number, yellow("○"), t.Text)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// printPending prints one line telling which lists have unfinished tasks, or
// nothing when there are none.
func printPending(w io.Writer, days []store.Day) error {
	var parts []string
	for _, day := range days {
		if left := day.Left(); left > 0 {
			parts = append(parts, fmt.Sprintf("%d in #%d", left, day.ID))
		}
	}
	if len(parts) == 0 {
		return nil
	}
	_, err := fmt.Fprintln(w, yellow("Still to do: "+strings.Join(parts, ", ")))
	return err
}

func printSummary(w io.Writer, day store.Day) error {
	_, err := fmt.Fprintln(w, faint(fmt.Sprintf("#%-3d %-15s  %d/%d done",
		day.ID, day.Date.Format(dayLayout), day.Done(), len(day.Tasks))))
	return err
}
