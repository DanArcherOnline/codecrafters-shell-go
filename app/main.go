package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var COMMANDS map[string]func([]string)

func initBuiltins() {
	COMMANDS = map[string]func([]string){
		"exit": exit,
		"echo": echo,
		"type": type_,
	}
}

func main() {
	initBuiltins()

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

		if command == "" {
			continue
		}

		commandName := commandParts[0]
		commandArgs := commandParts[1:]

		if command, ok := COMMANDS[commandName]; ok {
			command(commandArgs)
			continue
		}

		fmt.Println(command + ": command not found")
	}
}

func exit(args []string) {
	exitCode := 0
	if len(args) > 0 {
		exitCode, err := strconv.Atoi(args[0])
		if err != nil || (exitCode != 0 && exitCode != 1) {
			fmt.Println("Error parsing exit code: " + args[0])
			return
		}
	}
	os.Exit(exitCode)
}

func echo(args []string) {
	commandArgsString := strings.Join(args, " ")
	fmt.Println(commandArgsString)
}

func type_(args []string) {
	commandName := args[0]
	_, ok := COMMANDS[commandName]
	if ok {
		fmt.Println(commandName + " is a shell builtin")
		return
	}

	path := os.Getenv("PATH")
	pathParts := strings.Split(path, string(os.PathListSeparator))
	for _, pathPart := range pathParts {
		filePath := pathPart + "/" + commandName
		if isExecutable(filePath) {
			fmt.Println(commandName + " is " + filePath)
			return
		}
	}

	fmt.Println(args[0] + ": not found")
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}
