# 84. Tags and smart shelves

**Time:** 75 min
**Builds on:** [Lesson 81 ,  Series metadata](81-series-metadata.md) and [Lesson 48 ,  Library state and filter](../book-5-product/48-library-state.md). You need: saved tags and the library filter.

Tags are written by people, so they arrive in different shapes. `Mystery`, `mystery`, `#Mystery` and ` mystery ` should mean the same thing. Normalize once when the tag enters the store: trim the ends, lower-case it, drop a leading `#`, and collapse repeated spaces. Keep the display form simple; do not keep two spellings that mean one tag.

A smart shelf is a saved query. It has a name, a list of normalized tags and a mode. `and` means the series must have every tag. `or` means it needs at least one. The mode is part of the saved value. A typo in the mode is an error, not an `or` by accident.

An empty rule returns no series. An empty shelf that returned the whole library would look useful once and then hide the mistake. Make the empty state visible: "No series match this shelf." The reader can edit the rule.

This lab cleans a small library, applies one `and` rule, one `or` rule and one empty rule, and prints the matches in title order. Sorting the matches is important: a map or a source order would make the output change between runs.

## What you build

![84-tags-and-smart-shelves](../images/84-tags-and-smart-shelves.png)

Tags come from people, so the same tag arrives spelled four ways. A filter that compares raw strings misses three of them. The fix is to normalize once, when the tag enters the store, and to keep one spelling from then on.

A **smart shelf** is a saved query with a name, a list of tags and a mode. `and` needs every tag, `or` needs at least one. The mode is part of the saved value, and an unknown mode is an error rather than a silent `or`.

The app files are `internal/domain/domain.go` for normalization and `internal/ui/library.go` for the shelf row. The practice program cleans three series and runs the same three rules against them.

## Type this

The lab normalizes a tiny library, then runs three saved queries over it. `NormalizeTags` trims, lower-cases, drops a leading `#`, removes duplicates and sorts. `Rule.Matches` takes the mode `and` or `or` and answers a yes or no question. You have the library rows from Lesson 36 and the filter from Lesson 48.

`Series` holds a title and its tags. `Rule` holds a mode and a tag list, `Shelf` gives a rule a name, and `Matches` answers for one series. `NormalizeTag` cleans one tag and `NormalizeTags` cleans a list, so the same spelling is used by the shelf, the card and the saved file.

The first line is the tag set after normalization, so ` Mystery ` and `#Drama` collapse into `mystery` and `drama`. Each shelf prints its matches in title order. The empty shelf prints `none`, because an empty rule must not match the whole library.

```go
package main

import (
	"fmt"
	"sort"
	"strings"
)

type Series struct {
	Title string
	Tags  []string
}

func NormalizeTag(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.TrimPrefix(value, "#")
	return strings.Join(strings.Fields(value), " ")
}

func NormalizeTags(tags []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		clean := NormalizeTag(tag)
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true
		result = append(result, clean)
	}
	sort.Strings(result)
	return result
}

type Rule struct {
	Mode string
	Tags []string
}

type Shelf struct {
	Name string
	Rule Rule
}

func (r Rule) Matches(tags []string) bool {
	if len(r.Tags) == 0 {
		return false
	}
	have := map[string]bool{}
	for _, tag := range tags {
		have[NormalizeTag(tag)] = true
	}
	switch r.Mode {
	case "and":
		for _, tag := range r.Tags {
			if !have[NormalizeTag(tag)] {
				return false
			}
		}
		return true
	case "or":
		for _, tag := range r.Tags {
			if have[NormalizeTag(tag)] {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func main() {
	library := []Series{
		{Title: "Blue Hour", Tags: []string{" Mystery ", "#Drama", "mystery"}},
		{Title: "Salt", Tags: []string{"drama"}},
		{Title: "Orbit", Tags: []string{"Sci-Fi"}},
	}
	for i := range library {
		library[i].Tags = NormalizeTags(library[i].Tags)
	}

	all := map[string]bool{}
	for _, series := range library {
		for _, tag := range series.Tags {
			all[tag] = true
		}
	}
	tags := make([]string, 0, len(all))
	for tag := range all {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	fmt.Println("normalized:", strings.Join(tags, ", "))

	shelves := []Shelf{
		{Name: "Mystery + drama", Rule: Rule{Mode: "and", Tags: []string{"mystery", "drama"}}},
		{Name: "Drama", Rule: Rule{Mode: "or", Tags: []string{"drama"}}},
		{Name: "Empty", Rule: Rule{Mode: "and"}},
	}
	for _, shelf := range shelves {
		var matches []string
		for _, series := range library {
			if shelf.Rule.Matches(series.Tags) {
				matches = append(matches, series.Title)
			}
		}
		sort.Strings(matches)
		if len(matches) == 0 {
			fmt.Println(shelf.Name + ": none")
			continue
		}
		fmt.Println(shelf.Name + ": " + strings.Join(matches, ", "))
	}
}
```

`NormalizeTags` returns a new slice. Do not sort the caller's slice in place; another part of the app may still use its order. The set removes duplicates after normalization, so `Mystery` and `#mystery` become one tag.

The rule normalizes its own tags too. A shelf saved before a normalization change still matches. The library tags are also normalized after loading, which repairs old records without a separate migration step.

## Run this

```bash
go run main.go
```

## See this

```text
normalized: drama, mystery, sci-fi
Mystery + drama: Blue Hour
Drama: Blue Hour, Salt
Empty: none
```

## How it works

### Step 1: `NormalizeTag` is a pipeline of four steps

`TrimSpace`, `ToLower`, `TrimPrefix("#")` and `strings.Fields` joined by one space. Each step answers one shape of input: ` Mystery `, `#Drama`, `MYSTERY`. `strings.Fields` also collapses a run of spaces, which `TrimSpace` alone does not, so `sci   fi` becomes `sci fi` and two spellings stop existing. Run the steps in this order, because trimming after splitting leaves the inner spaces. For Tags and smart shelves, step Step 1: `NormalizeTag` is a pipeline of four steps matters because without it the value is wrong and the program fails. ### Step 2: deduplication needs a set and an order

`seen` stops the second spelling, and `sort.Strings` gives one order. A tag list that changes order between saves produces a diff on every load, and a shelf that stores tags in one order compares them in another. The set alone would remove duplicates and leave the order to the map, which changes between runs. Sorting after the set makes the output stable and the test simple.

### Step 3: an empty rule matches nothing

`if len(r.Tags) == 0 { return false }` is the decision from the lesson text. An empty shelf that returned the whole library looks useful for a day and then hides the mistake, because the reader trusts a list that was never filtered. A visible empty result sends the reader back to the rule. The same branch keeps a half-written shelf from showing every series at once.

### Step 4: `and` fails fast, `or` succeeds fast

The `and` branch returns `false` at the first missing tag, and the `or` branch returns `true` at the first match. Both stop early, and both read the same `have` set. One set and two loops means a tag is normalized once per series, not once per comparison. Build `have` outside the loop, or a fifty-tag shelf normalizes the same tags fifty times. It breaks when this part is missing in Tags and smart shelves, so the check exists for a reason. ### Step 5: the mode is data, not code

`Rule.Mode` is a string that is saved with the shelf, and the switch rejects anything that is not `and` or `or`. A mode stored as a `bool` cannot grow a third option, and a typo in a comparison would silently mean `or`. Keeping the mode in the record lets a shelf survive a restart unchanged, which is the whole point of saving it.

### Step 6: the model decides, the screen shows

`Rule.Matches` lives in the model, so a test proves `and`, `or` and the empty case without a window. The library screen asks for matches and draws rows. A mode check inside the widget would make `and` mean one thing in the shelf and another in the search field, and the difference would only show on a screen that nobody wrote a test for.

## Your turn

Keep the tag rules in the model. The screen should display the result, not decide what `and` means.

1. Add a tag normalizer in `internal/domain/domain.go`. It trims, lower-cases, removes one leading `#` and collapses runs of spaces. **Check:** ` #Mystery ` and `mystery` produce the same value.
2. Normalize tags when a series is saved and again after it is loaded in `internal/library/store.go`. Remove duplicates and keep one stable order. **Check:** a saved series with two spellings reloads with one tag.
3. Add a smart-shelf value in `internal/library/store.go`, beside the saved library. It holds a name, a mode and normalized tags. Reject a mode other than `and` or `or`. **Check:** an unknown mode returns an error at save time.
4. Add a match method with set logic. `and` requires every tag; `or` requires one; an empty rule matches nothing. **Check:** a series with only `drama` passes `or drama` and fails `and drama + mystery`.
5. Save shelves through the same store path as the series. Load them with the library and keep the saved order. **Check:** a restart returns the same shelf names, modes and tags.
6. Add a shelf selector to `internal/ui/library.go`. Filter the cards through the model and show `No series match this shelf` for an empty result. **Check:** a shelf with no matches shows the message, not every card.
7. Do not keep a hard-coded tag list in the screen. Build the tag choices from the loaded series. **Check:** add a new tag to a saved series, reload, and the new tag appears without a code change.
8. Run the shelf tests, then the full app tests and the race detector, and compare the demo. **Check:** the and-rule, or-rule and empty-shelf tests pass; the full suite exits 0; the demo is unchanged.

## Check your work

- [ ] Tag case, spaces and a leading `#` do not create separate tags.
- [ ] `and` and `or` give different results on the same library.
- [ ] An empty shelf shows no cards and a clear message.
- [ ] Shelves survive a save and a reload.
- [ ] The screen derives its tag list from saved series.

## If it fails

- **The same tag appears twice:** normalization happens after the duplicate check. Normalize first, then test the set.
- **An `and` shelf matches too much:** the code returns true after the first match. In `and` mode, return false on the first missing tag.
- **An empty shelf shows the whole library:** the empty check is missing or returns true. Return false before testing the tags.
- **A saved shelf stops matching after a restart:** the mode or tags were not stored. Save both fields and normalize the tags on load.
- **The shelf order changes after a reload:** shelves were stored in a map. Keep a slice, or sort by a saved position.

## Next

[Lesson 85 ,  Library sort and group](85-library-sort-and-group.md)
