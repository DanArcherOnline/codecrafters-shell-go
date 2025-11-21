package read

import (
	"os"
	"sort"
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
	cache.addBuiltinCommands()
	return cache
}

// FindMatches returns all commands that start with the given prefix, sorted alphabetically
func (c *AutoCompleterCache) FindMatches(prefix string) []string {
	c.ensureFresh()
	matches := c.cacheTrie.FindAllWithPrefix(prefix)
	sort.Strings(matches)
	return matches
}

// FindLongestCommonPrefix returns the longest common prefix among all commands that start with the given prefix
func (c *AutoCompleterCache) FindLongestCommonPrefix(prefix string) string {
	c.ensureFresh()
	matches := c.cacheTrie.FindAllWithPrefix(prefix)
	sort.Strings(matches)
	return c.findLongestCommonPrefix(matches)
}

func (*AutoCompleterCache) findLongestCommonPrefix(matches []string) string {
	if len(matches) == 0 {
		return ""
	}

	if len(matches) == 1 {
		return matches[0]
	}

	allRunes := convertMatchesToRunes(matches)
	minLength := findMinimumLength(allRunes)
	commonPrefixLength := findCommonPrefixLength(allRunes, minLength)

	return string(allRunes[0][:commonPrefixLength])
}

func convertMatchesToRunes(matches []string) [][]rune {
	allRunes := make([][]rune, len(matches))
	for i, match := range matches {
		allRunes[i] = []rune(match)
	}
	return allRunes
}

func findMinimumLength(allRunes [][]rune) int {
	minLength := len(allRunes[0])
	for _, runes := range allRunes[1:] {
		if len(runes) < minLength {
			minLength = len(runes)
		}
	}
	return minLength
}

func findCommonPrefixLength(allRunes [][]rune, maxPossibleLength int) int {
	firstRunes := allRunes[0]

	for i := 0; i < maxPossibleLength; i++ {
		expectedChar := firstRunes[i]
		for _, otherRunes := range allRunes[1:] {
			if otherRunes[i] != expectedChar {
				return i
			}
		}
	}

	return maxPossibleLength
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
	c.addBuiltinCommands()

	if path == "" {
		return
	}

	c.scanPathDirectories(path)
}

func (c *AutoCompleterCache) addBuiltinCommands() {
	builtins := c.commands.GetAll()
	for _, builtin := range builtins {
		c.cacheTrie.Insert(builtin)
	}
}

func (c *AutoCompleterCache) checkDirectoryChanges(path string) {
	for _, dir := range c.getPathDirectories(path) {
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

func (c *AutoCompleterCache) scanPathDirectories(path string) {
	for _, dir := range c.getPathDirectories(path) {
		c.scanAndAddDirectory(dir)
	}
}

func (*AutoCompleterCache) getPathDirectories(path string) []string {
	var directories []string
	pathDirs := strings.Split(path, string(os.PathListSeparator))
	for _, dir := range pathDirs {
		if dir != "" {
			directories = append(directories, dir)
		}
	}
	return directories
}

func (c *AutoCompleterCache) scanAndAddDirectory(dir string) {
	executables := c.scanDirectory(dir)
	for _, exe := range executables {
		c.cacheTrie.Insert(exe)
	}
}

func (c *AutoCompleterCache) scanDirectory(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var executables []string
	for _, entry := range entries {
		if c.isExecutable(entry) {
			executables = append(executables, entry.Name())
		}
	}

	return executables
}

func (*AutoCompleterCache) isExecutable(entry os.DirEntry) bool {
	if entry.IsDir() {
		return false
	}

	info, err := entry.Info()
	if err != nil {
		return false
	}

	mode := info.Mode()
	return mode.IsRegular() && (mode.Perm()&0111 != 0)
}
