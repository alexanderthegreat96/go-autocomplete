## 🚀 Go Auto-Complete / Word Suggestions
This is a high-performance Go implementation (re-imagined from a previous Python variant) for handling **Prefix-Trees (Tries)**. 

The goal of this project was to move away from Python's high-level abstractions and build a more memory-efficient, "closer-to-the-metal" data structure that mimics professional search engines.

I recently had a Google interview and they asked me to implement something that was capable of providing word suggestions. Obviously, I was wrong to approach it dictionary style, therefore, I had failed. After digging a bit deeper, I realized Google was actually expecting me to implement a Trie / Prefix Tree. In order to better understand the concepts, I decided to tackle the problem myself, first in Python, then in Go. Spoiler alert: some of the README.md is AI-generated, but i do not really care. What matters is, the code is not.

### 🧠 Why This Implementation?
* **C-Style Conciseness:** Uses type aliasing (`type Char = rune`) to combine Go's robust UTF-8 support with C-like syntax.
* **Encapsulated Logic:** Node manipulation is handled via `GetChild` and `AddChild` methods, keeping the main Trie logic clean and readable.
* **Memory Efficiency:** Utilizing Go's `map[Char]*Node` allows for $O(1)$ character lookups while only allocating memory for characters that actually exist in the dictionary.
* **Recursive Word Collection:** Implements a DFS (Depth-First Search) algorithm to crawl the tree and find suggestions once a prefix is matched.

### 📊 Performance Metrics
Based on testing with the `words_alpha.txt` dataset (~470,187 words):
- **Build Time:** ~250ms - 400ms (Hardware dependent)
- **Lookup Speed:** $O(L)$ where $L$ is the length of the query.
- **Search Complexity:** Constant time relative to dictionary size.

### 🛠️ Build
Compile and run the project locally using the native UI it comes with.

```bash
go build -o autocomplete .
./autocomplete
```

### 📸 Screenshots

#### **Startup & Dictionary Indexing**
The engine initializes by mapping the dataset into memory, providing real-time feedback on build latency.

![startup application](startup.png)

#### **Real-Time Suggestions**
As you type and press ENTER, the Trie traverses branches to collect valid completions instantly.

![suggestions screen](suggestions.png)

### 🛠 Usage Example
```go
// Initialize the Google-style Autocomplete
autocomplete := core.NewTrie()
count, _ := core.LoadDictionary(autocomplete, "words_alpha.txt")

fmt.Printf("Loaded %d words.\n", count)

// Get suggestions
results := autocomplete.Suggest("compu")
// Output: [computer, compute, computation, computing...]