package core

import (
	"fmt"
	"strings"
)

// closer to C
// hence why I aliased rune to Char
type Char = rune

type Node struct {
	// o(1) lookuop for the next char
	Children    map[Char]*Node
	IsEndOfWord bool
}

func (n *Node) GetChild(char Char) *Node {
	if n == nil || n.Children == nil {
		return nil
	}

	return n.Children[char]
}

func (n *Node) AddChild(char Char) *Node {
	if n.GetChild(char) == nil {
		n.Children[char] = &Node{Children: make(map[Char]*Node)}
	}

	return n.Children[char]
}

func (n *Node) GetChildren() map[Char]*Node {
	if n.Children == nil {
		return nil
	}

	return n.Children
}

// simple enough
// he root containers the pointer
// to the Node
type Trie struct {
	Root *Node
}

// constructor
// builds a Trie struct
// from which we derive the rest of the methods
func NewTrie() *Trie {
	return &Trie{
		Root: &Node{
			Children: make(map[rune]*Node),
		},
	}
}

func (t *Trie) Insert(word string) {
	current := t.Root
	// simply looping over the chars / runes
	for _, char := range word {
		// if no child is found
		// we can add each character
		child := current.GetChild(char)
		if child == nil {
			child = current.AddChild(char)
		}

		// now, current either is the child or has a child
		current = child
	}
	current.IsEndOfWord = true
}

// shorthand for returning all the nodes
// starting from root
// used mainly for debugging purposes in conjunction
// with Print()
func (t *Trie) GetNodes() *Node {
	return t.Root
}

func (t *Trie) Delete(word string) {
	t.deleteRecursive(t.Root, word, 0)
}

func (t *Trie) deleteRecursive(current *Node, word string, depth int) bool {
	if current == nil {
		return false
	}

	if depth == len(word) {
		if !current.IsEndOfWord {
			return false
		}

		current.IsEndOfWord = false
		return len(current.Children) == 0
	}

	char := Char(word[depth])
	child := current.GetChild(char)

	if child == nil {
		return false // no word found
	}

	shouldDeleteChild := t.deleteRecursive(child, word, depth+1)

	if shouldDeleteChild {
		// holy go
		delete(current.Children, char)
		return !current.IsEndOfWord && len(current.Children) == 0
	}

	return false
}

func (t *Trie) Print(node *Node, indent string) {
	if node == nil {
		return
	}

	for char, child := range node.Children {
		status := ""
		if child.IsEndOfWord {
			status = " (end)"
		}

		fmt.Printf("%s└── %c%s\n", indent, char, status)
		t.Print(child, indent+"    ")
	}
}

// full text search
// will return true
// if the last node char is found
// and that node has the property
// of IsEndOfWord set to true
func (t *Trie) Search(query string) bool {
	current := t.GetNodes()

	if current == nil {
		return false
	}

	// splitting by char
	// and trying to find words that
	// terminate
	for _, char := range query {
		child := current.GetChild(char)
		if child == nil {
			return false
		}

		// recursively keep shifting
		// the pointer from children
		// to the current item
		current = child
	}

	return current.IsEndOfWord
}

// starts with
// uses partial matching
// does not take into account IsEndOfWord

func (t *Trie) StartsWith(query string) bool {
	current := t.GetNodes()

	if current == nil {
		return false
	}

	for _, char := range query {
		child := current.GetChild(char)
		if child == nil {
			return false
		}

		current = child
	}

	return true
}

// suggest
// the actual implementation
// which returns a list of words
// based on the input

func (t *Trie) Suggest(query string) []string {
	current := t.Root
	if current == nil {
		return nil
	}

	// ensure lowercase input
	query = strings.ToLower(query)

	for _, char := range query {
		child := current.GetChild(char)
		if child == nil {
			return []string{} // nothing found
		}
		current = child
	}

	suggestions := []string{}
	t.collectWords(current, query, &suggestions)

	return suggestions
}

// recursive function that "collects" words
// based on their prefix
func (t *Trie) collectWords(node *Node, path string, output *[]string) {
	if node.IsEndOfWord {
		*output = append(*output, path)
	}

	for char, child := range node.Children {
		if child != nil {
			t.collectWords(child, path+string(char), output)
		}
	}
}
