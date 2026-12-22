package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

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

// printPending prints one line telling how many tasks are left in each of days,
// or nothing without days.
func printPending(w io.Writer, days []store.Day) error {
	if len(days) == 0 {
		return nil
	}
	parts := make([]string, 0, len(days))
	for _, day := range days {
		parts = append(parts, fmt.Sprintf("%d in #%d", day.Left(), day.ID))
	}
	_, err := fmt.Fprintln(w, yellow("Still to do: "+strings.Join(parts, ", ")))
	return err
}

type jsonDay struct {
	ID    int        `json:"id"`
	Date  string     `json:"date"`
	Tasks []jsonTask `json:"tasks"`
}

type jsonTask struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
	Done   bool   `json:"done"`
}

// printJSON prints days as an array, whatever their number, so that scripts
// always read the same shape.
func printJSON(w io.Writer, days []store.Day) error {
	out := make([]jsonDay, 0, len(days))
	for _, day := range days {
		tasks := make([]jsonTask, 0, len(day.Tasks))
		for i, t := range day.Tasks {
			tasks = append(tasks, jsonTask{Number: i + 1, Text: t.Text, Done: t.Done})
		}
		out = append(out, jsonDay{ID: day.ID, Date: day.Date.Format(time.DateOnly), Tasks: tasks})
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func printSummary(w io.Writer, day store.Day) error {
	_, err := fmt.Fprintln(w, faint(fmt.Sprintf("#%-3d %-15s  %d/%d done",
		day.ID, day.Date.Format(dayLayout), day.Done(), len(day.Tasks))))
	return err
}
