# 88. Duplicate merge

**Time:** 75 min
**Builds on:** [Lesson 49 ,  The library screen](../book-5-product/49-library-screen.md), [Lesson 50 ,  Continue reading and async load](../book-5-product/50-continue-and-async.md) and [Lesson 57 ,  Progress and history](../book-5-product/57-progress-history.md). You need: library rows, chapter counts and the progress record with its `UpdatedAt` field.


## What you build


![88-duplicate-merge](../images/88-duplicate-merge.png)

Two rows can describe one series: one from a folder, one from a source, with titles that differ by case, spaces or punctuation. The reader sees two covers for one story and opens the wrong one.

Merging is three steps, and mixing them is how data is lost. **Detection** groups rows that look the same. **Planning** chooses the row to keep and says what moves. **Applying** moves the chapters, tags and progress, then removes the other rows and saves once.

`Series` is the row. `Plan` is the decision: the primary row, the IDs to remove, the merged tags and the chapter total. `norm` builds the group key from the title, and `BuildPlan` refuses a group of one. `Apply` carries the plan out.

Progress is the saved record from Lesson 57, and its `UpdatedAt` field says which copy is newer. Step 6 uses that field to keep one record.

The plan stays visible before it runs. The reader must see the primary title, the chapters that move, and the rows that go away. A merge is not a place for a silent guess, because the removed row takes its progress with it.

The app file is `internal/library/store.go`. The lab builds a plan for three rows, applies it, and applies it a second time to show that nothing changes.


## Type this

The lab finds three rows with the same normalized title and author. It keeps the row with the most chapters, unions the tags, counts the chapters, and applies the plan twice to show that the second apply changes nothing.

`key` is the normalized title plus the author, so two records that differ only in case fall into one group. `BuildPlan` chooses the primary record and names the rest for removal. `Apply` moves the chapters and tags onto the primary. You have `Series`, chapters and the store from Book 3.

The `again=0` line is the test that matters. A merge must do the same thing when it is repeated. A merge that is not repeatable loses chapters when the reader presses the button twice.

```go
package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type Series struct {
	ID       string
	Title    string
	Author   string
	Tags     []string
	Chapters int
}

func norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func key(s Series) string {
	return norm(s.Title) + "|" + norm(s.Author)
}

type Plan struct {
	Key      string
	Primary  Series
	Remove   []string
	Tags     []string
	Chapters int
}

func BuildPlan(group []Series) (Plan, bool) {
	if len(group) < 2 {
		return Plan{}, false
	}
	work := append([]Series(nil), group...)
	slices.SortFunc(work, func(a, b Series) int {
		if a.Chapters != b.Chapters {
			if a.Chapters > b.Chapters {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	plan := Plan{Key: key(work[0]), Primary: work[0]}
	tags := make(map[string]bool)
	for _, s := range work {
		plan.Chapters += s.Chapters
		if s.ID != plan.Primary.ID {
			plan.Remove = append(plan.Remove, s.ID)
		}
		for _, tag := range s.Tags {
			tag = norm(tag)
			if tag != "" {
				tags[tag] = true
			}
		}
	}
	for tag := range tags {
		plan.Tags = append(plan.Tags, tag)
	}
	slices.Sort(plan.Tags)
	slices.Sort(plan.Remove)
	return plan, true
}

func Apply(plan Plan, all map[string]Series) int {
	merged := plan.Primary
	merged.Tags = append([]string(nil), plan.Tags...)
	merged.Chapters = plan.Chapters
	if old, ok := all[merged.ID]; ok && slices.Equal(old.Tags, merged.Tags) && old.Chapters == merged.Chapters {
		clean := true
		for _, id := range plan.Remove {
			if _, exists := all[id]; exists {
				clean = false
				break
			}
		}
		if clean {
			return 0
		}
	}
	all[merged.ID] = merged
	for _, id := range plan.Remove {
		delete(all, id)
	}
	return 1
}

func main() {
	rows := []Series{
		{ID: "s1", Title: "Blue Hour", Author: "Ana", Tags: []string{"drama", "classic"}, Chapters: 6},
		{ID: "s2", Title: "blue-hour", Author: "ANA", Tags: []string{"drama", "mystery"}, Chapters: 2},
		{ID: "s3", Title: "Blue  Hour", Author: "Ana", Tags: []string{"mystery"}, Chapters: 1},
	}
	groups := make(map[string][]Series)
	for _, s := range rows {
		groups[key(s)] = append(groups[key(s)], s)
	}
	plan, ok := BuildPlan(groups["blue hour|ana"])
	if !ok {
		fmt.Println("no duplicates")
		return
	}
	fmt.Printf("groups=%d key=%s\n", len(groups), plan.Key)
	fmt.Printf("primary=%s merged-chapters=%d tags=%s remove=%s\n",
		plan.Primary.ID, plan.Chapters, strings.Join(plan.Tags, ", "), strings.Join(plan.Remove, ", "))

state := make(map[string]Series)
	for _, s := range rows {
		state[s.ID] = s
	}
	fmt.Printf("applied=%d\n", Apply(plan, state))
	fmt.Printf("again=%d\n", Apply(plan, state))
}
```

`norm` drops punctuation, folds case and collapses spaces. `key` joins the normalized title and author. That is deliberately conservative: if two rows have different authors, they do not merge without a user decision.

The primary is the record holding the most chapters. A tie falls back to the ID, which makes the result stable. Tags are unioned, not replaced. Chapter counts are summed because the plan will move every chapter to the primary row.

`Apply` compares the merged value with the current primary and checks that every removed row is gone. If both conditions are true, it returns zero. That is idempotency: a retry after a save error does not count as a second change.


## Run this


```bash
go run main.go
```


## See this


```text
groups=1 key=blue hour|ana
primary=s1 merged-chapters=9 tags=classic, drama, mystery remove=s2, s3
applied=1
again=0
```


## How it works


### Step 1: the key folds what a person ignores

`norm` lower-cases, keeps letters, digits and spaces, turns punctuation into a space, and collapses runs. `blue-hour`, `Blue  Hour` and `BLUE HOUR` all become `blue hour`. A key built from the raw title groups almost nothing, and the reader keeps two covers for one series.

The author is part of `key`. Two different series can share a title, so grouping on the title alone merges two stories into one row and loses a whole library entry.

### Step 2: the group needs a stable primary

`BuildPlan` sorts the group before choosing. The primary is the record holding the most chapters; the ID breaks a tie. Without that rule, the row kept depends on map order, and a second merge in a fresh process keeps a different one.

Keeping the record with more chapters is the right first rule: it already holds most of the reading progress, so fewer chapters move. The ID tie-break is arbitrary but fixed, which is what the reader needs to see the same plan twice.

### Step 3: the plan is data

`Plan` holds the primary, the IDs to remove, the merged tags and the chapter total. The reader sees the plan before anything changes. An automatic merge with no plan is a delete with no undo, and a mis-keyed group loses a series that the reader cannot get back.

The tags are unioned, not replaced. Taking the primary's tags alone would drop a tag the reader added on the other row, and the tag would be unrecoverable after the save.

### Step 4: only a group of two or more

`len(group) < 2` returns `false`. A merge of one row is a no-op that still costs a save, and a plan with no `Remove` list hides the fact that nothing will change.

The guard sits in `BuildPlan`, not in the button. Every caller then gets the same answer, including a future menu action that nobody has written yet. For Duplicate merge, step Step 4: only a group of two or more matters because without it the value is wrong and the program fails. ### Step 5: apply moves, then saves once

Chapters, tags and progress move to the primary ID, the other records are removed, and one `Save` writes the result. A save per step leaves a library with the chapters moved and the old rows still present if the process stops between them.

`Apply` checks for an empty `Remove` list first. Applying the same plan twice then finds nothing to remove and changes nothing, which is why the demo prints `again=0` instead of a second set of moved chapters.


## Your turn

Build detection first, then show the plan, then apply it. Do not merge automatically.

1. Add a normalized key function next to the library model in `internal/library/store.go`. It must fold case, trim, collapse spaces and ignore punctuation. **Check:** `Blue Hour`, `blue-hour` and `BLUE  HOUR` produce the same key.
2. Group series by title and author. Keep groups with two or more rows, and sort the group IDs. **Check:** two rows with the same title but different authors stay in separate groups.
3. Build a merge plan. Put the record with more chapters first; break a tie with the ID; list the rows to remove; copy the primary title. **Check:** running the same input twice produces the same primary and removal order.
4. Union the tags. Normalize each tag, drop empty tags, and sort the result. Do not keep duplicate tags. **Check:** `Drama`, `drama ` and `mystery` produce two tags in fixed order.
5. Sum chapter counts in the plan. The primary already owns some chapters; the total is the primary count plus the counts of the rows that will disappear. In the apply step, move every chapter to the primary series ID and rewrite its `SeriesID`. **Check:** the primary has nine chapters and no chapter keeps a removed series ID.
6. Decide the progress rule in `internal/progress/store.go`. Keep the primary progress if it has a later `UpdatedAt`; otherwise keep the removed row with the most pages read. **Check:** a test with two progress records keeps exactly one, with the later page.
7. Apply the plan in one save and make apply idempotent. Write the backup before the change, update the primary, delete the removed rows and their progress, then save. If the save fails, restore the backup; a second apply returns zero changes and does not touch the store. **Check:** a fake saver that fails leaves the original three rows intact, and a second apply sees one save, not two.
8. Add a confirmation screen in `internal/ui/library.go`. It shows the primary title, the chapter total, the tag union and the rows that will disappear. **Check:** cancel changes nothing; confirm calls apply once.


## Check your work

- [ ] The duplicate key uses normalized title and author.
- [ ] The primary choice is stable when chapter counts tie.
- [ ] Tags are unioned and sorted, not replaced.
- [ ] Every chapter points at the primary after the merge.
- [ ] One progress record survives, and it is the chosen one.
- [ ] A failed save restores the original rows.


## If it fails

- **Two different authors merge:** the key must include the author. Do not key on title alone. - **The primary changes between runs:** sort ties by ID, not by map order. - **A chapter points at a deleted series:** update `SeriesID` for every chapter before deleting the old rows. - **Tags disappear after merge:** start with a set and union all rows; do not copy only the primary tags.

- **The second apply deletes another row:** check that removed IDs are absent before returning zero, and never reuse the removal list as a delete list without validation. - **A failed save leaves half a merge:** save a backup first and restore it on error. Do not delete rows before the new state is written.


## Next

[Lesson 89 ,  Bookmarks and notes](89-bookmarks-and-notes.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
