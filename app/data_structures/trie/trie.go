package trie

// Node represents a node in the Trie data structure
type Node struct {
	children map[rune]*Node
	isEnd    bool
}

// Trie is a prefix tree for efficient string lookup and prefix matching
type Trie struct {
	root *Node
}

// New creates a new empty Trie
func New() *Trie {
	return &Trie{
		root: &Node{
			children: make(map[rune]*Node),
		},
	}
}

// Insert adds a string to the Trie
func (t *Trie) Insert(s string) {
	node := t.root
	for _, char := range s {
		if node.children[char] == nil {
			node.children[char] = &Node{
				children: make(map[rune]*Node),
			}
		}
		node = node.children[char]
	}
	node.isEnd = true
}

// Search checks if a complete string exists in the Trie
func (t *Trie) Search(s string) bool {
	node := t.root
	for _, char := range s {
		if node.children[char] == nil {
			return false
		}
		node = node.children[char]
	}
	return node.isEnd
}

// StartsWith checks if any string in the Trie starts with the given prefix
func (t *Trie) StartsWith(prefix string) bool {
	node := t.root
	for _, char := range prefix {
		if node.children[char] == nil {
			return false
		}
		node = node.children[char]
	}
	return true
}

// FindAllWithPrefix returns all strings in the Trie that start with the given prefix
func (t *Trie) FindAllWithPrefix(prefix string) []string {
	node := t.root
	for _, char := range prefix {
		if node.children[char] == nil {
			return nil
		}
		node = node.children[char]
	}

	var results []string
	t.collectStrings(node, prefix, &results)
	return results
}

func (t *Trie) collectStrings(node *Node, prefix string, results *[]string) {
	if node.isEnd {
		*results = append(*results, prefix)
	}

	for char, child := range node.children {
		t.collectStrings(child, prefix+string(char), results)
	}
}

// Clear removes all strings from the Trie
func (t *Trie) Clear() {
	t.root = &Node{
		children: make(map[rune]*Node),
	}
}
