package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var COMMANDS map[string]func([]string)

func initBuiltins() {
	COMMANDS = map[string]func([]string){
		"exit": exit,
		"echo": echo,
		"type": type_,
		"pwd":  printWorkingDirectory,
		"cd":   changeDirectory,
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

		for i, part := range commandParts {
			if part == "~" {
				commandParts[i] = os.Getenv("HOME")
			}
		}

		commandName := commandParts[0]
		commandArgs := commandParts[1:]

		if command, ok := COMMANDS[commandName]; ok {
			command(commandArgs)
			continue
		}

		_, ok := findExecutablePath(commandName)
		if ok {
			cmd := exec.Command(commandName, commandArgs...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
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

	filePath, ok := findExecutablePath(commandName)
	if ok {
		fmt.Println(commandName + " is " + filePath)
		return
	}

	fmt.Println(commandName + ": not found")
}

func findExecutablePath(commandName string) (string, bool) {
	path := os.Getenv("PATH")
	pathParts := strings.Split(path, string(os.PathListSeparator))
	for _, pathPart := range pathParts {
		filePath := pathPart + "/" + commandName
		if isExecutable(filePath) {
			return filePath, true
		}
	}
	return "", false
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}

func printWorkingDirectory(args []string) {
	if len(args) > 0 {
		fmt.Println("pwd: too many arguments")
		return
	}

	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error getting working directory: " + err.Error())
		return
	}
	fmt.Println(dir)
}

func changeDirectory(args []string) {
	if len(args) > 1 {
		fmt.Println("cd: too many arguments")
		return
	}

	path := args[0]

	info, err := os.Stat(path)
	if err != nil {
		fmt.Println("cd: " + path + ": No such file or directory")
		return
	}

	if !info.IsDir() {
		fmt.Println("cd: " + path + ": Not a directory")
		return
	}

	err = os.Chdir(path)
	if err != nil {
		fmt.Println("cd: " + path + ": " + err.Error())
		return
	}
}
