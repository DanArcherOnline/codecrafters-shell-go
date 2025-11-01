package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		command = strings.TrimSpace(command)
		commandParts := strings.Split(command, " ")

		if len(commandParts) == 0 {
			continue
		}

		commandName := commandParts[0]
		commandArgs := commandParts[1:]

		if commandName == "exit" {
			exitCode := 0
			if len(commandArgs) > 0 {
				exitCode, err = strconv.Atoi(commandArgs[0])
				if err != nil || (exitCode != 0 && exitCode != 1) {
					fmt.Fprintln(os.Stderr, "Error parsing exit code: "+commandArgs[0])
					continue
				}
			}
			os.Exit(exitCode)
		}

		fmt.Println(command + ": command not found")
	}
}
