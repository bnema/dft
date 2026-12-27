package cli

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	separator  = "," // between tasks, and between task numbers
	latestList = 0   // not a valid ID: they start at 1
)

// splitTasks cuts a sentence on the separator and drops empty tasks and extra
// spaces.
func splitTasks(args []string) []string {
	var tasks []string
	for part := range strings.SplitSeq(strings.Join(args, " "), separator) {
		if task := strings.Join(strings.Fields(part), " "); task != "" {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

// parseDone reads task numbers separated by commas, such as 1,3, then
// optionally a list ID. Without an ID, list is latestList.
func parseDone(args []string) (list int, numbers []int, err error) {
	if len(args) == 0 {
		return 0, nil, errors.New("which task? example: dft -d 1")
	}
	if len(args) > 2 {
		return 0, nil, errors.New("separate task numbers with commas, then give one list ID: dft -d 1,2 3")
	}
	for field := range strings.SplitSeq(args[0], separator) {
		n, err := strconv.Atoi(field)
		if err != nil {
			return 0, nil, fmt.Errorf("%q: want task numbers separated by commas, without spaces, such as 1,2", args[0])
		}
		numbers = append(numbers, n)
	}
	if len(args) == 2 {
		if list, err = parseListID(args[1]); err != nil {
			return 0, nil, err
		}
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
