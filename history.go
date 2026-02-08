package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// initHistory komut geçmişi dosyasını hazırlar
func initHistory(home string) error {
	mshDir := filepath.Join(home, "msh")
	if err := os.MkdirAll(mshDir, 0700); err != nil {
		return err
	}

	historyFile = filepath.Join(mshDir, ".msh_history")

	// Dosya yoksa oluştur
	if _, err := os.Stat(historyFile); os.IsNotExist(err) {
		if _, err := os.Create(historyFile); err != nil {
			return err
		}
	}

	// Geçmiş komut sayısını oku
	file, err := os.Open(historyFile)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		commandCount++
	}

	return scanner.Err()
}

// saveCommand komutu geçmişe kaydeder
func saveCommand(input string) error {
	if historyFile == "" || strings.TrimSpace(input) == "" {
		return nil
	}

	// 200 komutu aştıysak dosyayı sıfırla
	if commandCount >= maxHistory {
		if err := os.Truncate(historyFile, 0); err != nil {
			return err
		}
		commandCount = 0
	}

	file, err := os.OpenFile(historyFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer file.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s] %s\n", timestamp, input)

	_, err = file.WriteString(entry)
	if err == nil {
		commandCount++
	}
	return err
}

// loadHistory geçmiş komutları yükler
func loadHistory() ([]string, error) {
	var history []string

	file, err := os.Open(historyFile)
	if err != nil {
		return history, nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.Contains(line, "]") {
			// Timestamp'ı çıkar
			parts := strings.SplitN(line, "]", 2)
			if len(parts) > 1 {
				command := strings.TrimSpace(parts[1])
				if command != "" {
					history = append(history, command)
				}
			}
		}
	}

	return history, scanner.Err()
}
