package main

import (
	"os"
	"strings"
)

// GetUsername kullanıcı adını döndürür
func GetUsername() string {
	username = os.Getenv("USER")
	if username == "" {
		username = "unknown"
	}
	return username
}

// shortenPath yolu kısaltır (~ kullanır)
func shortenPath(path, home string) string {
	if strings.HasPrefix(path, home) {
		return "~" + path[len(home):]
	}
	return path
}

// isRoot root olup olmadığını kontrol eder
func isRoot() bool {
	return os.Geteuid() == 0
}
