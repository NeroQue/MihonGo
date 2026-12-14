# 71. The extension manifest

**Time:** 60 min
**Builds on:** [Lesson 33 — Settings and paths](../book-3-core/33-settings-and-paths.md) and [Lesson 39 — The Source interface](../book-4-sources/39-source-interface.md). You need: a config folder and the source contract.

An extension adds a source without a new build of the app. The safe version is **data**, not a downloaded program. A small JSON manifest says where the source lives and which four URLs it uses.

The format here is new, and it is not a Tachiyomi or Mihon extension. Those are compiled programs, and running one safely needs a sandbox. So the course keeps extensions as data: the app stays portable and the risk stays small. A repository can then offer extensions on every platform: the app reads the manifest, checks it, and talks to the same HTTP endpoints as any other source.

The full field table, the index format and the four response shapes are in [the extension format reference](../reference/extensions.md).

## What you build

Two sources are hard-coded in Book 4. A third source should not need a Go build from you, and a user should be able to add one without reading your code.

An **extension** is a JSON file that describes a source: an ID, a name, a version, a base URL and four endpoint paths. The app reads the file and uses it as a source. The file is data, so every rule about it is a test, and a bad file is rejected before it reaches the network.

The lab decodes and validates one manifest. A **regular expression** is a text pattern; `idPattern` and `versionPattern` describe a legal ID and a three-part version. The app files are `internal/extensions/manifest.go` and the repository from Lesson 72.

## Type this

The program decodes and checks one manifest. `good` and `bad` are two JSON strings in `main`, so the file needs no disk access. `Manifest` matches the JSON, and its `Endpoints` field holds the four paths. `Validate` decides whether the values are legal.

Watch three details. The struct tags name the JSON keys, so `json.Unmarshal` can fill a field whose Go name differs. `regexp.MustCompile` runs before any user input, so a broken pattern stops the program at startup instead of a user's click. `Validate` returns an error that names the field and the value; the second output line is that error for the ID `Example Source`.

Without this check, an installed file can point the app at `file:///etc/passwd` or at a path outside its base URL. Lesson 33 gave the app its config folder, and Lesson 39 fixed the source contract. Nothing here touches the network.

```go
package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type Endpoints struct {
	Search   string `json:"search"`
	Series   string `json:"series"`
	Chapters string `json:"chapters"`
	Pages    string `json:"pages"`
}

type Manifest struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Version   string    `json:"version"`
	BaseURL   string    `json:"baseURL"`
	Language  string    `json:"language,omitempty"`
	NSFW      bool      `json:"nsfw,omitempty"`
	Endpoints Endpoints `json:"endpoints"`
}

// A regular expression is a text pattern. The two patterns below describe a
// safe ID and a three-part version; they do not parse JSON.
var (
	idPattern      = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

func (m Manifest) Validate() error {
	if !idPattern.MatchString(m.ID) {
		return fmt.Errorf("extension: invalid id %q", m.ID)
	}
	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("extension %s: empty name", m.ID)
	}
	if !versionPattern.MatchString(m.Version) {
		return fmt.Errorf("extension %s: invalid version %q", m.ID, m.Version)
	}
	u, err := url.Parse(m.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("extension %s: invalid base URL", m.ID)
	}
	for name, endpoint := range map[string]string{
		"search":   m.Endpoints.Search,
		"series":   m.Endpoints.Series,
		"chapters": m.Endpoints.Chapters,
		"pages":    m.Endpoints.Pages,
	} {
		if !strings.HasPrefix(endpoint, "/") || strings.ContainsAny(endpoint, " \t") {
			return fmt.Errorf("extension %s: bad %s endpoint", m.ID, name)
		}
	}
	return nil
}

const good = `{
  "id": "example",
  "name": "Example Source",
  "version": "1.0.0",
  "baseURL": "https://example.test",
  "language": "en",
  "endpoints": {
    "search": "/search?q={query}&page={page}",
    "series": "/series/{id}",
    "chapters": "/series/{id}/chapters",
    "pages": "/chapters/{id}/pages"
  }
}`

const bad = `{
  "id": "Example Source",
  "name": "Bad",
  "version": "1.0.0",
  "baseURL": "https://example.test",
  "endpoints": {
    "search": "/search",
    "series": "/series/{id}",
    "chapters": "/series/{id}/chapters",
    "pages": "/chapters/{id}/pages"
  }
}`

func main() {
	var m Manifest
	if err := json.Unmarshal([]byte(good), &m); err != nil {
		fmt.Println("decode:", err)
		return
	}
	if err := m.Validate(); err != nil {
		fmt.Println("good:", err)
		return
	}
	fmt.Printf("%s %s: %d endpoints\n", m.ID, m.Version, 4)

	var b Manifest
	if err := json.Unmarshal([]byte(bad), &b); err != nil {
		fmt.Println("decode:", err)
		return
	}
	fmt.Println("bad:", b.Validate())
}
```

The ID is lower-case and stable. It is the prefix for every remote ID, so a user can install two sources that both call a series `blue` without a collision. The version has three numbers so the app can compare updates without guessing.

## Run this

```bash
go run main.go
```

## See this

```text
example 1.0.0: 4 endpoints
bad: extension: invalid id "Example Source"
```

## How it works

### Step 1: the ID pattern is a promise to the store

`^[a-z0-9][a-z0-9._-]{0,63}$` allows lower-case letters, digits, dot, underscore and dash, and starts with a letter or a digit. The ID becomes a folder name and part of every series ID. A slash or a space in it breaks both: the folder path splits, and `example/series:1` no longer parses as one ID. The pattern is narrow on purpose. A wider pattern lets an ID carry a slash, and the folder write then fails at install time, long after the file was accepted.

### Step 2: a version has three numbers

`^[0-9]+\.[0-9]+\.[0-9]+$` accepts `1.0.0` and rejects `1.0` and `v1`. The app compares versions as text today, so a fixed shape keeps that comparison honest. A two-part version sorts above `1.0.0` in a text comparison, and the update prompt then offers a downgrade. Lesson 73 uses the version to decide whether to update. A loose pattern cannot be compared safely later.

### Step 3: the URL is parsed, not matched

`url.Parse` plus a check on `u.Scheme` and `u.Host` rejects `file:///etc/passwd` and a bare word. A prefix check on `"http"` would accept `httpfoo:bar`, which is not a web address. Parsing answers the real question: is this an absolute http or https address with a host. A string match only answers what it was written to answer. A prefix check cannot tell a scheme from a word that starts the same way.

### Step 4: every endpoint is a path

`strings.HasPrefix(endpoint, "/")` and the check for `..` keep an endpoint inside the base URL. An endpoint of `../../admin` resolves outside the source, and the app sends a request the extension author never intended. The `Endpoints` struct has four fields, and each one passes the same rule; checking only `Search` leaves three doors open. The check runs over all four fields, and a validator that skips one cannot see the request it lets through. One unchecked field is enough to break the base-URL rule.

### Step 5: the error names the field

`extension %s: invalid version %q` starts with the extension ID and then the rule that failed. A user who installs a broken file sees which file and which field, and can fix the file. `invalid manifest` alone sends them to the documentation for a guess, and most users stop there. A message that names the field cannot be misunderstood.

## Your turn

The manifest is data, so every rule is a test.

1. Add `internal/extensions/manifest.go` with `Manifest` and `Endpoints`. **Check:** a valid fixture decodes with all four endpoints.
2. Add `Validate` for the ID, name, version, base URL and endpoints. **Check:** each bad fixture returns a different, useful error.
3. Write one test for a valid manifest and one for each rejection. Run `go test ./internal/extensions`. **Check:** every rejection test fails for the intended reason, not a shared error.
4. Store installed manifests in `internal/extensions/repository.go`. **Check:** a save and reload keeps the endpoints unchanged.

## Check your work

- [ ] The ID rejects capitals and an empty value.
- [ ] The version has exactly three number groups.
- [ ] The base URL is `http` or `https` and has a host.
- [ ] All four endpoints start with `/`.

## If it fails

- **A capital ID passes:** the pattern is case-sensitive; check it before `strings.ToLower`.
- **An empty endpoint passes:** check `HasPrefix(endpoint, "/")` for every field, not only search.
- **The error names the wrong field:** validate one field at a time and include its name.
- **A downloaded manifest runs code:** stop. This format is data only; there is no loader.

## Next

[Lesson 72 — The repository index](72-repository-index.md)
