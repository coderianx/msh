package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

var (
	username     string
	prevDir      string
	lastExitCode int
	historyFile  string
	commandCount int
	isLoginShell bool
)

func main() {
	fmt.Println("Welcome to Maestro Shell")
	fmt.Println("msh 1.0 - github.com/coderianx/msh\n")

	username = GetUsername()
	home := os.Getenv("HOME")
	prevDir, _ = os.Getwd()

	// Konfigürasyonu başlat
	if err := initConfig(home); err != nil {
		fmt.Println("Warning: Could not initialize config:", err)
	}

	// Komut geçmişini başlat
	if err := initHistory(home); err != nil {
		fmt.Println("Warning: Could not initialize history:", err)
	}

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTSTP)

	go func() {
		for sig := range sigs {
			if sig == os.Interrupt {
				fmt.Println("\nCaught Ctrl+C (SIGINT) - command cancelled")
			} else if sig == syscall.SIGTSTP {
				fmt.Println("\nCaught Ctrl+Z (SIGTSTP) - process stopped")
			}
		}
	}()

	reader := bufio.NewScanner(os.Stdin)

	for {
		cwd, _ := os.Getwd()
		shortCwd := shortenPath(cwd, home)

		promptChar := "$"
		promptColor := Cyan
		if isRoot() {
			promptChar = "#"
			promptColor = Red
		}

		fmt.Printf(
			"%s%s@maestro %s > %s%s%s ",
			promptColor,
			username,
			shortCwd,
			promptColor,
			promptChar,
			Reset,
		)

		if !reader.Scan() {
			fmt.Println()
			break
		}

		input := strings.TrimSpace(reader.Text())
		if input == "" {
			continue
		}

		// Komutu geçmişe kaydet
		saveCommand(input)

		// exit
		if input == "exit" {
			fmt.Println("GoodBye!")
			fmt.Println("Created by @coderianx")
			break
		}

		// PIPE operatörü
		if strings.Contains(input, "|") {
			parts := strings.Split(input, "|")
			var commands [][]string

			for _, part := range parts {
				fields := strings.Fields(strings.TrimSpace(part))
				if len(fields) == 0 {
					fmt.Println("Invalid pipe syntax")
					commands = nil
					break
				}

				commands = append(commands, fields)
			}

			if len(commands) > 0 {
				if err := runPipe(commands); err != nil {
					fmt.Println("Pipe error:", err)
				}
			}
			continue
		}

		args := strings.Fields(input)
		cmdName := args[0]

		// Alias kontrolü
		if aliasCmd, ok := getAlias(cmdName); ok {
			aliasArgs := strings.Fields(aliasCmd)
			args = append(aliasArgs, args[1:]...)
			cmdName = args[0]
		}

		// Built-in komutlar
		if cmdName == "print" {
			handlePrint(args)
			continue
		}

		if cmdName == "echo" {
			handleEcho(args)
			continue
		}

		if cmdName == "$?" {
			handleExitCode()
			continue
		}

		if cmdName == "history" {
			if err := handleHistory(); err != nil {
				fmt.Println("history error:", err)
			}
			continue
		}

		if cmdName == "cd" {
			handleCD(args, home)
			continue
		}

		if cmdName == "pwd" {
			handlePwd()
			continue
		}

		if cmdName == "export" {
			handleExport(args)
			continue
		}

		if cmdName == "alias" {
			handleAlias(args)
			continue
		}

		if cmdName == "env" {
			handleEnv(args)
			continue
		}

		if cmdName == "clear" {
			handleClear()
			continue
		}

		if cmdName == "uname" {
			handleUname(args)
			continue
		}

		if cmdName == "whoami" {
			handleWhoami()
			continue
		}

		if cmdName == "type" {
			handleType(args)
			continue
		}

		if cmdName == "config" {
			handleConfig(args)
			continue
		}

		if cmdName == "pushd" {
			handlePushd(args, home)
			continue
		}

		if cmdName == "popd" {
			handlePopd()
			continue
		}

		if cmdName == "root" {
			handleRoot()
			continue
		}

		// yönlendirme desteği
		args, redirectOp, redirectTarget, err := parseCommand(input)
		if err != nil {
			fmt.Println("Parse error:", err)
			lastExitCode = 1
			continue
		}

		if len(args) == 0 {
			continue
		}

		// system command
		if redirectOp != "" {
			if err := executeWithRedirection(args, redirectOp, redirectTarget); err != nil {
				fmt.Println("Command error:", err)
				lastExitCode = 1
			} else {
				lastExitCode = 0
			}
		} else {
			cmd := exec.Command(args[0], args[1:]...)
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				fmt.Println("Command not found or error:", err)
				if exitErr, ok := err.(*exec.ExitError); ok {
					lastExitCode = exitErr.ExitCode()
				} else {
					lastExitCode = 1
				}
			} else {
				lastExitCode = 0
			}
		}
	}
}
