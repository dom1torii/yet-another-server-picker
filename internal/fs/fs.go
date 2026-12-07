package fs

import (
	"bufio"
	"log"
	"os"
	"os/user"
	"path/filepath"
	"runtime"

	"github.com/dom1torii/yet-another-server-picker/internal/platform/perms"
)

func GetHomeDir() string {
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
		if usr, err := user.Lookup(sudoUser); err == nil {
			return usr.HomeDir
		}
	}

	if home := os.Getenv("HOME"); home != "" {
		return home
	}

	// should work for windows idk
	usr, err := user.Current()
	if err != nil {
		log.Fatalln("Failed to get user:", err)
	}
	return usr.HomeDir
}

func GetStateDir() string {
	var stateDir string

	if runtime.GOOS == "windows" {
		// windows not tested
		stateDir = os.Getenv("LOCALAPPDATA")

		if stateDir == "" {
			stateDir = filepath.Join(GetHomeDir(), "AppData", "Local")
		}

		return stateDir
	} else {
		stateDir = os.Getenv("XDG_STATE_HOME")

		if stateDir == "" {
			stateDir = filepath.Join(GetHomeDir(), ".local", "state")
		}
	}

	return stateDir
}

func EnsureDirectory(path string) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatalln("Failed to create directory: ", err)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		f, err := os.Create(path)
		if err != nil {
			log.Fatalln("Failed to create file: ", err)
		}
		if err := f.Close(); err != nil {
			log.Fatalln("Failed to close file: ", err)
		}
	}

	// on linux, we won't be able to edit files we create, so we need to change ownership of the files
	perms.FixPermissions(dir)
	perms.FixPermissions(path)
}

func IsFileEmpty(filePath string) bool {
	info, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return true
	} else if err != nil {
		log.Fatalln("Failed to get file info:", err)
	}

	return info.Size() == 0
}

func GetFileLineCount(filePath string) int {
	f, err := os.Open(filePath)
	if err != nil {
		log.Fatalln("Failed to open file:", err)
	}

	defer func() {
		if err := f.Close(); err != nil {
			log.Fatalln("Failed to close file:", err)
		}
	}()

	scanner := bufio.NewScanner(f)

	lines := 0
	for scanner.Scan() {
		lines++
	}

	if err := scanner.Err(); err != nil {
		log.Fatalln("Failed to read file:", err)
	}

	return lines
}
