package read

import (
	"os"
	"strings"
	"time"

	"github.com/codecrafters-io/shell-starter-go/app/commands"
	"github.com/codecrafters-io/shell-starter-go/app/data_structures/trie"
)

// AutoCompleterCache manages the cache of commands for auto-completion
type AutoCompleterCache struct {
	cacheTrie   *trie.Trie
	commands    *commands.Commands
	lastPath    string
	dirModTimes map[string]time.Time
}

// NewAutoCompleterCache creates a new cache initialized with builtin commands
func NewAutoCompleterCache(cmds *commands.Commands) *AutoCompleterCache {
	cache := &AutoCompleterCache{
		cacheTrie:   trie.New(),
		commands:    cmds,
		dirModTimes: make(map[string]time.Time),
	}

	builtins := cmds.GetAll()
	for _, builtin := range builtins {
		cache.cacheTrie.Insert(builtin)
	}

	return cache
}

// FindMatches returns all commands that start with the given prefix
func (c *AutoCompleterCache) FindMatches(prefix string) []string {
	c.ensureFresh()
	return c.cacheTrie.FindAllWithPrefix(prefix)
}

// ensureFresh checks if the cache needs to be refreshed and updates it if necessary
func (c *AutoCompleterCache) ensureFresh() {
	currentPath := os.Getenv("PATH")

	if currentPath != c.lastPath {
		c.refreshCache(currentPath)
		c.lastPath = currentPath
		return
	}

	if currentPath == "" {
		return
	}

	c.checkDirectoryChanges(currentPath)
}

func (c *AutoCompleterCache) refreshCache(path string) {
	c.cacheTrie.Clear()
	c.dirModTimes = make(map[string]time.Time)

	builtins := c.commands.GetAll()
	for _, builtin := range builtins {
		c.cacheTrie.Insert(builtin)
	}

	if path == "" {
		return
	}

	pathDirs := strings.Split(path, string(os.PathListSeparator))
	for _, dir := range pathDirs {
		if dir != "" {
			c.scanAndAddDirectory(dir)
		}
	}
}

func (c *AutoCompleterCache) checkDirectoryChanges(path string) {
	pathDirs := strings.Split(path, string(os.PathListSeparator))
	for _, dir := range pathDirs {
		if dir == "" {
			continue
		}

		info, err := os.Stat(dir)
		if err != nil {
			continue
		}

		modTime := info.ModTime()
		lastModTime, exists := c.dirModTimes[dir]

		if !exists || modTime.After(lastModTime) {
			c.scanAndAddDirectory(dir)
			c.dirModTimes[dir] = modTime
		}
	}
}

func (c *AutoCompleterCache) scanAndAddDirectory(dir string) {
	executables := c.scanDirectory(dir)
	for _, exe := range executables {
		c.cacheTrie.Insert(exe)
	}
}

func (c *AutoCompleterCache) scanDirectory(dir string) []string {
	var executables []string

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		mode := info.Mode()
		isExecutable := mode.IsRegular() && (mode.Perm()&0111 != 0)
		if isExecutable {
			executables = append(executables, entry.Name())
		}
	}

	return executables
}
