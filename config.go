package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	configFile    string
	profileFile   string
	aliasMap      map[string]string
	envVars       map[string]string
	customPrompt  string
	historyLength int
)

// initConfig konfigürasyon dosyalarını başlatır
func initConfig(home string) error {
	aliasMap = make(map[string]string)
	envVars = make(map[string]string)

	mshDir := filepath.Join(home, ".config", "msh")
	if err := os.MkdirAll(mshDir, 0700); err != nil {
		return err
	}

	configFile = filepath.Join(mshDir, "mshrc")
	profileFile = filepath.Join(mshDir, "profile")

	// Varsayılan ayarlar
	customPrompt = ""
	historyLength = 200

	// Konfigürasyon dosyası yoksa oluştur
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		if err := createDefaultConfig(configFile); err != nil {
			return err
		}
	}

	// Profil dosyası yoksa oluştur
	if _, err := os.Stat(profileFile); os.IsNotExist(err) {
		if err := createDefaultProfile(profileFile); err != nil {
			return err
		}
	}

	// Konfigürasyonu yükle
	if err := loadConfig(); err != nil {
		return err
	}

	// Profili yükle (ortam değişkenleri)
	if err := loadProfile(); err != nil {
		return err
	}

	return nil
}

// createDefaultConfig varsayılan mshrc dosyasını oluşturur
func createDefaultConfig(path string) error {
	defaultConfig := `# Maestro Shell Configuration File
# Bu dosya ~/.config/msh/mshrc konumundadır

# Alias tanımları
# alias komut="gerçek_komut"
alias ll="ls -lah"
alias la="ls -A"
alias l="ls -CF"
alias grep="grep --color=auto"
alias mkdir="mkdir -pv"

# Ortam değişkenleri (export VARIABLE=value)
export EDITOR=vi
export PAGER=less

# Prompt özelleştirmesi
# prompt="${username}@${hostname}:${pwd}$ "

# Komut geçmişi ayarları
# history_length=1000

# Örnek: renkli dosya adları
alias ls="ls --color=auto"
`

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(defaultConfig)
	return err
}

// createDefaultProfile varsayılan profil dosyasını oluşturur
func createDefaultProfile(path string) error {
	defaultProfile := `# Maestro Shell Profile
# Login shell başlarken çalıştırılan dosya
# ~/.config/msh/profile konumundadır

# Ortam değişkenlerini ayarla
export PATH=$PATH:$HOME/.local/bin
export LANG=en_US.UTF-8
export TERM=xterm-256color

# Başlangıç mesajı
# (Bu dosya sadece login shell başlarken çalışır)
`

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(defaultProfile)
	return err
}

// loadConfig mshrc dosyasını yükler
func loadConfig() error {
	file, err := os.Open(configFile)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Boş satırları ve yorum satırlarını atla
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Alias
		if strings.HasPrefix(line, "alias ") {
			parseLine := strings.TrimPrefix(line, "alias ")
			parts := strings.SplitN(parseLine, "=", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				// Tırnak işaretlerini kaldır
				value = strings.Trim(value, "\"'")
				aliasMap[name] = value
			}
		}

		// Export (ortam değişkenleri)
		if strings.HasPrefix(line, "export ") {
			parseLine := strings.TrimPrefix(line, "export ")
			parts := strings.SplitN(parseLine, "=", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				// Tırnak işaretlerini kaldır
				value = strings.Trim(value, "\"'")
				// $PATH gibi değişkenleri genişlet
				value = expandVariables(value)
				os.Setenv(name, value)
				envVars[name] = value
			}
		}

		// Custom prompt
		if strings.HasPrefix(line, "prompt=") {
			customPrompt = strings.TrimPrefix(line, "prompt=")
			customPrompt = strings.Trim(customPrompt, "\"'")
		}

		// history_length
		if strings.HasPrefix(line, "history_length=") {
			lengthStr := strings.TrimPrefix(line, "history_length=")
			fmt.Sscanf(lengthStr, "%d", &historyLength)
		}
	}

	return scanner.Err()
}

// loadProfile profil dosyasını yükler
func loadProfile() error {
	file, err := os.Open(profileFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // Dosya yoksa sorun yok
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Export işleme
		if strings.HasPrefix(line, "export ") {
			parseLine := strings.TrimPrefix(line, "export ")
			parts := strings.SplitN(parseLine, "=", 2)
			if len(parts) == 2 {
				name := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				value = strings.Trim(value, "\"'")
				value = expandVariables(value)
				os.Setenv(name, value)
				envVars[name] = value
			}
		}
	}

	return scanner.Err()
}

// expandVariables $VARIABLE referanslarını genişletir
func expandVariables(value string) string {
	// $HOME, $PATH vb genişletme
	value = strings.ReplaceAll(value, "$HOME", os.Getenv("HOME"))
	value = strings.ReplaceAll(value, "$PATH", os.Getenv("PATH"))
	value = strings.ReplaceAll(value, "$USER", os.Getenv("USER"))

	// Kendi tanımladığımız değişkenleri genişlet
	for key, val := range envVars {
		value = strings.ReplaceAll(value, "$"+key, val)
		value = strings.ReplaceAll(value, "${"+key+"}", val)
	}

	return value
}

// getAlias alias değerini döndürür
func getAlias(name string) (string, bool) {
	val, ok := aliasMap[name]
	return val, ok
}

// setAlias yeni alias ekler
func setAlias(name, command string) {
	aliasMap[name] = command
}

// removeAlias aliası siler
func removeAlias(name string) {
	delete(aliasMap, name)
}

// getEnv ortam değişkeni değerini döndürür
func getEnv(name string) string {
	return os.Getenv(name)
}

// setEnv ortam değişkeni ayarlar
func setEnv(name, value string) error {
	envVars[name] = value
	return os.Setenv(name, value)
}

// saveAlias aliası konfigürasyon dosyasına kaydeder
func saveAlias(name, command string) error {
	aliasMap[name] = command

	// Dosyaya ekle
	file, err := os.OpenFile(configFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer file.Close()

	entry := fmt.Sprintf("\nalias %s=\"%s\"\n", name, command)
	_, err = file.WriteString(entry)
	return err
}

// listAliases tüm aliasları listeler
func listAliases() {
	if len(aliasMap) == 0 {
		fmt.Println("No aliases defined")
		return
	}

	for name, command := range aliasMap {
		fmt.Printf("alias %s=\"%s\"\n", name, command)
	}
}

// listEnvVars ortam değişkenlerini listeler
func listEnvVars() {
	if len(envVars) == 0 {
		fmt.Println("No custom environment variables")
		return
	}

	for name, value := range envVars {
		fmt.Printf("export %s=\"%s\"\n", name, value)
	}
}
