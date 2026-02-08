package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
)

// handlePrint "print" built-in komutunu işler
func handlePrint(args []string) {
	if len(args) > 1 {
		fmt.Println(strings.Join(args[1:], " "))
	}
	lastExitCode = 0
}

// handleExitCode exit kodunu gösterir
func handleExitCode() {
	fmt.Println(lastExitCode)
}

// handleHistory geçmiş komutları listeler
func handleHistory() error {
	history, err := loadHistory()
	if err != nil {
		return err
	}

	for i, cmd := range history {
		fmt.Printf("%d  %s\n", i+1, cmd)
	}
	lastExitCode = 0
	return nil
}

// handleCD dizin değiştirir
func handleCD(args []string, home string) {
	currentDir, _ := os.Getwd()
	var target string

	if len(args) < 2 || args[1] == "~" {
		target = home
	} else if args[1] == "-" {
		target = prevDir
	} else {
		target = args[1]
	}

	if err := os.Chdir(target); err != nil {
		fmt.Println("cd error:", err)
	} else {
		prevDir = currentDir
	}
}

// handleRoot sudoyla yeniden başlatır
func handleRoot() {
	fmt.Println("Restarting Maestro Shell as root...")

	exe, err := os.Executable()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	cmd := exec.Command("sudo", exe)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Println("Failed to restart as root:", err)
	}
}

// handleAlias alias komutunu işler
func handleAlias(args []string) {
	if len(args) == 1 {
		// Tüm aliasları listele
		listAliases()
		lastExitCode = 0
		return
	}

	if len(args) < 3 || args[1] != "=" {
		fmt.Println("Usage: alias name=\"command\"")
		lastExitCode = 1
		return
	}

	name := args[0]
	command := strings.Join(args[2:], " ")
	command = strings.Trim(command, "\"'")

	if err := saveAlias(name, command); err != nil {
		fmt.Println("Alias error:", err)
		lastExitCode = 1
	} else {
		lastExitCode = 0
	}
}

// handleExport export komutunu işler
func handleExport(args []string) {
	if len(args) == 1 {
		// Tüm ortam değişkenlerini listele
		listEnvVars()
		lastExitCode = 0
		return
	}

	if len(args) < 2 {
		fmt.Println("Usage: export VARIABLE=value")
		lastExitCode = 1
		return
	}

	varDef := strings.Join(args[1:], " ")
	parts := strings.SplitN(varDef, "=", 2)

	if len(parts) != 2 {
		fmt.Println("Usage: export VARIABLE=value")
		lastExitCode = 1
		return
	}

	name := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])
	value = strings.Trim(value, "\"'")
	value = expandVariables(value)

	if err := setEnv(name, value); err != nil {
		fmt.Println("Export error:", err)
		lastExitCode = 1
	} else {
		lastExitCode = 0
	}
}

// handlePwd mevcut dizini gösterir
func handlePwd() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Println("pwd error:", err)
		lastExitCode = 1
		return
	}
	fmt.Println(cwd)
	lastExitCode = 0
}

// handleEcho metin gösterir
func handleEcho(args []string) {
	if len(args) > 1 {
		fmt.Println(strings.Join(args[1:], " "))
	}
	lastExitCode = 0
}

// handleEnv ortam değişkenlerini listeler
func handleEnv(args []string) {
	if len(args) > 1 {
		varName := args[1]
		if val := os.Getenv(varName); val != "" {
			fmt.Println(val)
		} else {
			lastExitCode = 1
			return
		}
	} else {
		// Tüm ortam değişkenlerini listele
		environ := os.Environ()
		sort.Strings(environ)
		for _, env := range environ {
			fmt.Println(env)
		}
	}
	lastExitCode = 0
}

// handleClear ekranı temizler
func handleClear() {
	fmt.Print("\033[H\033[2J")
	lastExitCode = 0
}

// handleUname sistem bilgilerini gösterir
func handleUname(args []string) {
	if len(args) > 1 && args[1] == "-a" {
		fmt.Printf("%s %s\n", os.Getenv("TERM"), os.Getenv("SHELL"))
	} else {
		fmt.Println("msh shell")
	}
	lastExitCode = 0
}

// handleWhoami kullanıcı adını gösterir
func handleWhoami() {
	fmt.Println(username)
	lastExitCode = 0
}

// handlePushd dizin stack'ine ekler
func handlePushd(args []string, home string) {
	if len(args) < 2 {
		fmt.Println("Usage: pushd <directory>")
		lastExitCode = 1
		return
	}

	// Şimdilik basit implementasyon
	target := args[1]
	if target == "~" {
		target = home
	}

	if err := os.Chdir(target); err != nil {
		fmt.Println("pushd error:", err)
		lastExitCode = 1
	} else {
		cwd, _ := os.Getwd()
		fmt.Println(cwd)
		lastExitCode = 0
	}
}

// handlePopd dizin stack'inden çıkarır
func handlePopd() {
	// Basit implementasyon
	if err := os.Chdir(prevDir); err != nil {
		fmt.Println("popd error:", err)
		lastExitCode = 1
	} else {
		cwd, _ := os.Getwd()
		fmt.Println(cwd)
		lastExitCode = 0
	}
}

// handleType komutun türünü gösterir
func handleType(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: type <command>")
		lastExitCode = 1
		return
	}

	cmd := args[1]

	// Built-in komutları kontrol et
	builtins := []string{
		"print", "history", "cd", "pwd", "echo", "export",
		"alias", "env", "clear", "uname", "whoami", "type",
		"config", "exit", "root",
	}

	for _, b := range builtins {
		if cmd == b {
			fmt.Printf("%s is a shell builtin\n", cmd)
			lastExitCode = 0
			return
		}
	}

	// Alias kontrol et
	if aliasCmd, ok := getAlias(cmd); ok {
		fmt.Printf("%s is aliased to '%s'\n", cmd, aliasCmd)
		lastExitCode = 0
		return
	}

	// System komutları kontrol et
	if path, err := which(cmd); err == nil {
		fmt.Printf("%s is %s\n", cmd, path)
		lastExitCode = 0
	} else {
		fmt.Printf("%s: not found\n", cmd)
		lastExitCode = 1
	}
}

// handleConfig konfigürasyon dosyasını açar
func handleConfig(args []string) {
	fmt.Printf("Configuration file: %s\n", configFile)
	fmt.Printf("Profile file: %s\n", profileFile)
	fmt.Printf("History file: %s\n", historyFile)

	if len(args) > 1 && args[1] == "reload" {
		if err := loadConfig(); err != nil {
			fmt.Println("Error reloading config:", err)
			lastExitCode = 1
			return
		}
		fmt.Println("Configuration reloaded")
	}

	lastExitCode = 0
}

// which komutu sistem PATH'inde arar
func which(cmd string) (string, error) {
	// PATH'deki dizinleri kontrol et
	path := os.Getenv("PATH")
	dirs := strings.Split(path, ":")

	for _, dir := range dirs {
		filePath := fmt.Sprintf("%s/%s", dir, cmd)
		if _, err := os.Stat(filePath); err == nil {
			return filePath, nil
		}
	}

	return "", fmt.Errorf("command not found")
}
