package commands

import (
	"fmt"
)

var commandNames []string

func SetCommandNames (names []string) {
	commandNames = append(commandNames, names...)
}

func HandleType(args ...string) error {
	if len(args) == 0 {
		return nil
	}

	if len(args) != 1 {
		return fmt.Errorf("type command requires exactly one argument")
	}

	if len(args) > 2 {
		return fmt.Errorf("type command requires exactly one argument")
	}

	for _, cmd := range commandNames {
		if cmd == args[0] {
			fmt.Printf("%s is a shell bulitin\n", cmd)
			return nil
		}
	}
	return fmt.Errorf("%s is not a shell bulitin", args[0])
}