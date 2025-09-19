package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/sabrek15/Ownshell/commands"
)

func repl() {
		fmt.Fprint(os.Stdout, "$ ")

		input, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Println("Error reading Input: ", err)
			os.Exit(0)
		}

		words := cleanedInput(input)
		commandName := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		if command, exists := getCommand()[commandName]; exists {
			err := command.callback(args...)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			fmt.Println(commandName + ": command not found")
		}
}

func cleanedInput(s string) []string {
	words := strings.Fields(s);
	return words
}


type Command struct {
	name		string
	description	string
	callback	func(...string) error
}


func getCommand() map[string]Command {
	return map[string]Command{
		"exit" : {
			name: "exit <integer>",
			description: "The exit utility shall cause the shell to exit from its current execution environment with the exit status specified by the unsigned decimal integer n.",
			callback: commands.HandleExit,
		},
		"echo" : {
			name: "echo <string>",
			description: "The echo utility writes its arguments to standard output, followed by a <newline>. If there are no arguments, only the <newline> is written.",
			callback: commands.HandleEcho,
		},
		"type" : {
			name: "type <command>",
			description: "The type command helps to find weather <command> is bulitin or not",
			callback: commands.HandleType,
		},
	}
}
