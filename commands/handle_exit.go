package commands

import (
	"fmt"
	"os"
	"strconv"
)

func HandleExit(args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("exit command requires exactly one argument (the exit code)")
	}

	if len(args) > 2 {
		return fmt.Errorf("exit command requires exactly one argument (the exit code)")
	}

	integer, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid exit code '%s': must be an integer", args[0])
	}

	os.Exit(integer)
	return nil
}