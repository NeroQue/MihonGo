# Review lab: Book 7 (extensions)

**Time:** 20 min. Revisits Lessons 71–75.

## Task

Parse a tiny extension manifest and print its name and version.

## Type this

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Manifest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func main() {
	data := []byte(`{"name":"demo","version":"1.0.0"}`)
	var m Manifest
	_ = json.Unmarshal(data, &m)
	fmt.Println(m.Name, m.Version)
}
```

## Run this

```
go run main.go
```

## See this

```
demo 1.0.0
```

## Check

- The manifest uses JSON tags.
- An unknown field does not break parsing.