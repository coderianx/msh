# Maestro Shell (msh)

Maestro Shell is a modern command-line shell written in Go. It's a lightweight and fast shell application that combines basic bash functionality with modern features. Now fully capable of being your system's primary shell with configuration files, aliases, and environment variables.

## ✨ Features

### Core Features
- 🎯 **Built-in Commands**: 20+ commands including print, cd, pwd, alias, export, history, and more
- 📊 **Pipe Support**: Chain commands together (`|`)
- 📝 **Redirection**: Input/Output redirection (`>`, `>>`, `<`)
- 📜 **Command History**: Automatically stores commands with timestamps
- 🎨 **Colored Prompt**: Color-coded display with username, directory, and status
- 🔐 **Root Support**: Gain sudo access with the `root` command
- ⌨️ **Signal Handling**: Ctrl+C and Ctrl+Z support

### Advanced Features (New!)
- ⚙️ **Configuration System**: `~/.config/msh/mshrc` for full customization
- 🏠 **Profile Support**: `~/.config/msh/profile` for login shell initialization
- 📌 **Alias Management**: Create and manage command aliases
- 🔧 **Environment Variables**: Full `export` support
- 🔍 **Command Type Detection**: `type` command to identify command sources
- 📈 **Shell Status**: `config` command to view configuration info
- 🧹 **Screen Management**: `clear` command and directory stack (`pushd`/`popd`)
- 📊 **System Info**: `uname`, `whoami` commands

## Installation

### go Installation
```bash
go install github.com/coderianx/msh@latest
```

### Quick Installation (System-wide)

```bash
cd ~/Software/msh
./install.sh
```

This script will:
1. Build msh
2. Install it to `/usr/local/bin/msh`
3. Set it as your default shell (optional)
4. Create configuration directories

### Manual Installation

#### Step 1: Clone the Repository

```bash
git clone https://github.com/coderianx/msh.git
cd msh
```

#### Step 2: Build

```bash
go build -o msh
```

#### Step 3: Install System-wide

```bash
sudo cp msh /usr/local/bin/
sudo chmod +x /usr/local/bin/msh
```

#### Step 4: Set as Default Shell

```bash
chsh -s /usr/local/bin/msh
```

#### Step 5: (Optional) Customize Configuration

Edit `~/.config/msh/mshrc` to add aliases and environment variables

Now you can run `msh` directly from your terminal.

## Usage

### Basic Commands

```bash
# List files/directories
msh > ls -la

# Change directory
msh > cd /home

# Go to home directory
msh > cd ~

# Go to previous directory
msh > cd -

# Exit
msh > exit
```

### Built-in Commands

#### print
Use `print` instead of echo:

```bash
msh > print Hello World
Hello World
```

#### history
View command history:

```bash
msh > history
1  ls -la
2  cd /home
3  print test
```

#### $?
View the exit code of the last command:

```bash
msh > ls
msh > $?
0
```

#### root
Restart the shell as root:

```bash
msh > root
```

### Pipe (|)

Chain commands together:

```bash
msh > ls -la | grep .go
msh > cat file.txt | grep pattern | wc -l
```

### Redirection

#### Write Output to File (>)
```bash
msh > ls -la > output.txt
```

#### Append Output to File (>>)
```bash
msh > echo data >> output.txt
```

#### Read Input from File (<)
```bash
msh > sort < input.txt
```

## Project Structure

```
msh/
├── main.go          # Main program and REPL loop
├── constants.go     # Colors and constants
├── history.go       # Command history operations
├── executor.go      # Command execution (pipe, redirection)
├── builtins.go      # Built-in commands
├── utils.go         # Utility functions
├── go.mod           # Go module definition
├── README.md        # This file
└── ROADMAP.md       # Development roadmap
```

## File Descriptions

- **main.go**: Main program, REPL loop, and command processing
- **constants.go**: ANSI colors and constants
- **history.go**: Command history management and storage
- **executor.go**: System command execution, pipes, and redirection
- **builtins.go**: Built-in commands like print, cd, history, root
- **utils.go**: Utility functions like GetUsername, shortenPath, isRoot

## Command History

Command history is stored in `~/.msh/.msh_history`. The last 200 commands are preserved.

History file format:
```
[2026-02-07 14:30:45] ls -la
[2026-02-07 14:31:12] cd /home
[2026-02-07 14:31:25] print test
```

## Future Features

The following features may be added in the future:

- Command completion (tab completion)
- Command search (history search)
- Alias support
- Script execution
- Command line editor improvements

## Author

Created by [@coderianx](https://github.com/coderianx)

## License

[MIT](./LICENSE)