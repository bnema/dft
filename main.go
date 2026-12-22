// Command dft (Don't Forget This) keeps a small to-do list for each day.
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	if err := newRootCmd(time.Now).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "dft:", err)
		os.Exit(1)
	}
}
