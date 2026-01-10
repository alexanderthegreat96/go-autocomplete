package core

import (
	"os"
	"reflect"
	"sort"
	"testing"
)

func TestTrie_BasicOperations(t *testing.T) {
	trie := NewTrie()

	words := []string{"apple", "app", "bat", "ball"}
	for _, w := range words {
		trie.Insert(w)
	}

	t.Run("Search existing words", func(t *testing.T) {
		if !trie.Search("apple") {
			t.Error("expected to find 'apple'")
		}
		if !trie.Search("app") {
			t.Error("expected to find 'app'")
		}
	})

	t.Run("Search non-existing words", func(t *testing.T) {
		if trie.Search("apples") {
			t.Error("did not expect to find 'apples'")
		}
		if trie.Search("ba") {
			t.Error("did not expect to find 'ba' as a full word")
		}
	})

	t.Run("StartsWith (Prefix matching)", func(t *testing.T) {
		if !trie.StartsWith("ba") {
			t.Error("expected prefix 'ba' to exist")
		}
		if trie.StartsWith("cat") {
			t.Error("did not expect prefix 'cat' to exist")
		}
	})
}

func TestTrie_Suggest(t *testing.T) {
	trie := NewTrie()
	words := []string{"car", "cart", "cat", "dog"}
	for _, w := range words {
		trie.Insert(w)
	}

	tests := []struct {
		query    string
		expected []string
	}{
		{"ca", []string{"car", "cart", "cat"}},
		{"dog", []string{"dog"}},
		{"z", []string{}},
	}

	for _, tt := range tests {
		t.Run("Query: "+tt.query, func(t *testing.T) {
			got := trie.Suggest(tt.query)

			sort.Strings(got)
			sort.Strings(tt.expected)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Suggest(%q) = %v; want %v", tt.query, got, tt.expected)
			}
		})
	}
}

func TestTrie_Delete(t *testing.T) {
	trie := NewTrie()
	trie.Insert("apple")
	trie.Insert("app")

	trie.Delete("apple")

	if trie.Search("apple") {
		t.Error("expected 'apple' to be deleted")
	}
	if !trie.Search("app") {
		t.Error("expected 'app' to still exist after deleting 'apple'")
	}
}

func TestLoadDictionary(t *testing.T) {
	content := "Apple\n  \nbanana\nCHERRY\n"
	tmpFile, err := os.CreateTemp("", "test_dict_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	trie := NewTrie()
	count, err := LoadDictionary(trie, tmpFile.Name())

	if err != nil {
		t.Fatalf("LoadDictionary failed: %v", err)
	}

	if count != 3 {
		t.Errorf("expected 3 words, got %d", count)
	}

	if !trie.Search("apple") {
		t.Error("expected 'apple' to be in trie and lowercase")
	}
	if !trie.Search("cherry") {
		t.Error("expected 'cherry' to be in trie and lowercase")
	}
}
