package main

import "github.com/sabrek15/Ownshell/commands"

func main() {
	availableCommands := getCommand()
	
	var commandNames []string
	for name := range availableCommands {
		commandNames = append(commandNames, name)
	}

	commands.SetCommandNames(commandNames)

	for {
		repl();
	}
}

