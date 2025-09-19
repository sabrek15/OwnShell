package commands

import (
	"fmt"
	"strings"
)

func HandleEcho(args ...string) error {
	if len(args) == 0 {
		fmt.Println()
		return nil
	}

	echo := strings.Join(args, " ")
	fmt.Println(echo)
	return nil
}