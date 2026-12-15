# Review lab: Book 2 (Go basics)

**Time:** 20 min. Revisits Lessons 4–12.

## Task

Write a program that reads a JSON file of books, prints titles sorted by year, and writes a backup copy.

## Type this

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Book struct {
	Title string `json:"title"`
	Year  int    `json:"year"`
}

func main() {
	data, _ := os.ReadFile("books.json")
	var books []Book
	_ = json.Unmarshal(data, &books)
	sort.Slice(books, func(i, j int) bool { return books[i].Year < books[j].Year })
	for _, b := range books {
		fmt.Println(b.Year, b.Title)
	}
	_ = os.WriteFile("books.bak", data, 0o644)
}
```

## Run this

```
printf '[{"title":"B","year":2020},{"title":"A","year":2010}]' > books.json
go run main.go
```

## See this

```
2010 A
2020 B
```

## Check

- `books.bak` exists and matches `books.json`.
- The sort uses integers, not strings.