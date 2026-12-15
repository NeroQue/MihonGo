# Review lab: Book 5 (product state)

**Time:** 20 min. Revisits Lessons 47–57.

## Task

Build a small state struct with a mutex and a debounced save.

## Type this

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

type State struct {
	mu    sync.Mutex
	value int
	timer *time.Timer
}

func (s *State) Set(v int) {
	s.mu.Lock()
	s.value = v
	s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(100*time.Millisecond, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		fmt.Println("saved:", s.value)
	})
}

func main() {
	s := &State{}
	s.Set(1)
	s.Set(2)
	time.Sleep(200 * time.Millisecond)
}
```

## Run this

```
go run main.go
```

## See this

```
saved: 2
```

## Check

- Only one "saved" line prints, not two.
- The final value is 2, not 1.