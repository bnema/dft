package cli

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	taskSeparator = ";"
	listSeparator = ":" // between a list ID and a task number
	todayList     = 0   // not a valid ID: they start at 1
)

// splitTasks cuts a sentence on the separator and drops empty tasks and extra
// spaces.
func splitTasks(args []string) []string {
	var tasks []string
	for part := range strings.SplitSeq(strings.Join(args, " "), taskSeparator) {
		if task := strings.Join(strings.Fields(part), " "); task != "" {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

// parseTaskRefs reads task numbers such as 3, in today's list, or 12:3, in list
// 12. They must all be in the same list.
func parseTaskRefs(args []string) (list int, numbers []int, err error) {
	if len(args) == 0 {
		return 0, nil, errors.New("which task? example: dft -d 1")
	}
	for i, arg := range args {
		id, number := todayList, arg
		if before, after, ok := strings.Cut(arg, listSeparator); ok {
			if id, err = parseListID(before); err != nil {
				return 0, nil, err
			}
			number = after
		}
		n, err := strconv.Atoi(number)
		if err != nil {
			return 0, nil, fmt.Errorf("%q is not a task number", arg)
		}
		if i > 0 && id != list {
			return 0, nil, errors.New("check tasks of one list at a time")
		}
		list = id
		numbers = append(numbers, n)
	}
	return list, numbers, nil
}

// parseListID reads a list ID, written 12 or #12.
func parseListID(arg string) (int, error) {
	id, err := strconv.Atoi(strings.TrimPrefix(arg, "#"))
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%q is not a list ID", arg)
	}
	return id, nil
}

// cutArg removes the first arg equal to name and tells whether there was one.
func cutArg(args []string, name string) ([]string, bool) {
	i := slices.Index(args, name)
	if i < 0 {
		return args, false
	}
	return slices.Delete(args, i, i+1), true
}
