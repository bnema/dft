// Package view prints lists, for people or for scripts.
package view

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

// Text prints lists for people.
type Text struct {
	W io.Writer
}

// Day prints one list with its tasks.
func (t Text) Day(day store.Day) error {
	return t.print(formatDay(day))
}

// Overview prints today's list, unless it is empty, and one line for each
// previous list.
func (t Text) Overview(today store.Day, previous []store.Day) error {
	var b strings.Builder
	if len(today.Tasks) > 0 {
		b.WriteString(formatDay(today))
	}
	for _, day := range previous {
		b.WriteString(formatSummary(day))
	}
	return t.print(b.String())
}

// Reminder prints today's list while something is left to do in it, then one
// line telling how many tasks are left in each pending list.
func (t Text) Reminder(today store.Day, pending []store.Day) error {
	var text string
	if today.Left() > 0 {
		text = formatDay(today)
	}
	if len(pending) > 0 {
		text += formatPending(pending)
	}
	return t.print(text)
}

func (t Text) print(text string) error {
	if text == "" {
		return nil // stay silent: not even an empty write
	}
	_, err := io.WriteString(t.W, text)
	return err
}

func formatDay(day store.Day) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", bold(day.Date.Format(dayLayout)), faint(fmt.Sprintf("#%d", day.ID)))
	for i, task := range day.Tasks {
		number := faint(fmt.Sprintf("%3d", i+1))
		if task.Done {
			fmt.Fprintf(&b, "%s %s %s\n", number, green("✓"), struck(task.Text))
		} else {
			fmt.Fprintf(&b, "%s %s %s\n", number, yellow("○"), task.Text)
		}
	}
	return b.String()
}

func formatSummary(day store.Day) string {
	return faint(fmt.Sprintf("#%-3d %-15s  %d/%d done",
		day.ID, day.Date.Format(dayLayout), day.Done(), len(day.Tasks))) + "\n"
}

func formatPending(days []store.Day) string {
	parts := make([]string, 0, len(days))
	for _, day := range days {
		parts = append(parts, fmt.Sprintf("%d in #%d", day.Left(), day.ID))
	}
	return yellow("Still to do: "+strings.Join(parts, ", ")) + "\n"
}
