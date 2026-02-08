package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// parseCommand ayrıştırır: "ls -la > file.txt" -> ["ls", "-la"], ">", "file.txt"
func parseCommand(input string) ([]string, string, string, error) {
	// Yönlendirme operatörlerini kontrol et
	var redirectOp string
	var redirectTarget string

	redirectOps := []string{">>", ">", "<"}
	for _, op := range redirectOps {
		if strings.Contains(input, op) {
			parts := strings.Split(input, op)
			if len(parts) != 2 {
				return nil, "", "", fmt.Errorf("invalid redirection syntax")
			}
			input = strings.TrimSpace(parts[0])
			redirectOp = op
			redirectTarget = strings.TrimSpace(parts[1])
			break
		}
	}

	args := strings.Fields(input)
	return args, redirectOp, redirectTarget, nil
}

// executeWithRedirection komutu yönlendirme ile çalıştırır
func executeWithRedirection(args []string, redirectOp string, redirectTarget string) error {
	if len(args) == 0 {
		return fmt.Errorf("no command specified")
	}

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stderr = os.Stderr

	// stdin ayarla
	if redirectOp == "<" {
		file, err := os.Open(redirectTarget)
		if err != nil {
			return err
		}
		defer file.Close()
		cmd.Stdin = file
	} else {
		cmd.Stdin = os.Stdin
	}

	// stdout ayarla
	if redirectOp == ">" {
		file, err := os.Create(redirectTarget)
		if err != nil {
			return err
		}
		defer file.Close()
		cmd.Stdout = file
	} else if redirectOp == ">>" {
		file, err := os.OpenFile(redirectTarget, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		defer file.Close()
		cmd.Stdout = file
	} else {
		cmd.Stdout = os.Stdout
	}

	return cmd.Run()
}

// runPipe pipe operatörü ile komutları çalıştırır
func runPipe(commands [][]string) error {
	if len(commands) == 0 {
		return nil
	}

	var cmds []*exec.Cmd
	var prevReader io.ReadCloser

	for i, args := range commands {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stderr = os.Stderr

		// stdin ayarla
		if i == 0 {
			cmd.Stdin = os.Stdin
		} else {
			cmd.Stdin = prevReader
		}

		// stdout ayarla
		if i < len(commands)-1 {
			reader, writer := io.Pipe()
			cmd.Stdout = writer
			prevReader = reader
		} else {
			cmd.Stdout = os.Stdout
		}

		cmds = append(cmds, cmd)
	}

	// başlat
	for _, cmd := range cmds {
		if err := cmd.Start(); err != nil {
			return err
		}
	}

	// pipe writerları kapat
	for i := 0; i < len(cmds)-1; i++ {
		cmds[i].Stdout.(*io.PipeWriter).Close()
	}

	// bekle
	for _, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			return err
		}
	}

	return nil
}
