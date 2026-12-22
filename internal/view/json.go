package view

import (
	"encoding/json"
	"io"
	"slices"
	"time"

	"bnema.dev/dft/internal/store"
)

// JSON prints lists for scripts. The output is always an array of lists,
// whatever their number, so that scripts read a single shape.
type JSON struct {
	W io.Writer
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

// Day prints one list.
func (j JSON) Day(day store.Day) error {
	return j.print([]store.Day{day})
}

// Overview prints today's list, unless it is empty, and the previous ones.
func (j JSON) Overview(today store.Day, previous []store.Day) error {
	if len(today.Tasks) > 0 {
		previous = slices.Insert(previous, 0, today)
	}
	return j.print(previous)
}

// Reminder prints the lists with unfinished tasks.
func (j JSON) Reminder(today store.Day, pending []store.Day) error {
	if today.Left() > 0 {
		pending = slices.Insert(pending, 0, today)
	}
	return j.print(pending)
}

func (j JSON) print(days []store.Day) error {
	out := make([]jsonDay, 0, len(days))
	for _, day := range days {
		tasks := make([]jsonTask, 0, len(day.Tasks))
		for i, t := range day.Tasks {
			tasks = append(tasks, jsonTask{Number: i + 1, Text: t.Text, Done: t.Done})
		}
		out = append(out, jsonDay{ID: day.ID, Date: day.Date.Format(time.DateOnly), Tasks: tasks})
	}
	enc := json.NewEncoder(j.W)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
