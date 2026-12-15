# 71. The extension manifest

**Time:** 60 min
**Builds on:** [Lesson 33 ,  Settings and paths](../book-3-core/33-settings-and-paths.md) and [Lesson 39 ,  The Source [[interface](../reference/glossary.md#interface)](../reference/glossary.md#interface)](../book-4-sources/39-source-interface.md). You need: a config folder and the source contract.

A Mihon extension is an Android app. It ships as an `.apk` file that you install next to the reader, and the file holds compiled Kotlin code plus a manifest. That manifest names the class the reader must create, and the class does the scraping. A Go program cannot load this code, so the course uses an extension engine: a small Java server that installs the APK and calls the class for you.

The app still has to decide which files are worth sending to the engine. A repository index lists hundreds of extensions, and one bad entry costs a download and a failed install. The lab decodes one real index entry into `Extension`, keeps its catalogue entries in `Source`, and asks `Validate` whether the entry is safe to install. Without that check a package can point at a different class, an APK can sit outside the repository, or an English extension can hide in the Japanese list.

## What you build

![71-extension-manifest](../images/71-extension-manifest.png)

The engine installs what you ask it to install. The app reads the repository index from GitHub, shows the names, and sends one package name when the user picks a row.

This lesson builds the check that runs before that request. The entry fields are the real ones: `pkg`, `apk`, `lang`, `code`, `version`, `nsfw`, `sources`. The app file is `internal/engine/queries.go`, which holds `Extension` and `Source`; `internal/engine/client.go` holds the calls. Your app does not have that folder yet: make `internal/engine` and a file `queries.go` in it before you start the tasks, then put `Extension`, `Source` and `Validate` there. Later lessons add to the same files.

## Type this

The program decodes one entry from a real repository index. `Extension` matches the JSON keys, and `Validate` decides whether the entry is legal. `Source` is the nested list of catalogues that the APK exposes; a source with no name or no ID tells the engine nothing.

Four rules shape the check. The package name carries the language and the class. The last version number equals `code`. The APK field is a file name inside the repository, not a path. Every catalog entry has a name and an ID. A wrong package name sends the engine after a file that no repository holds, so the user waits for a download that fails instead of reading. `main` prints the good entry, then the language error from a copy that says `en` while its package says `all`.

```go
package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

type Source struct {
	Name string `json:"name"`
	Lang string `json:"lang"`
	ID   string `json:"id"`
}

type Extension struct {
	Name    string   `json:"name"`
	Pkg     string   `json:"pkg"`
	APK     string   `json:"apk"`
	Lang    string   `json:"lang"`
	Code    int      `json:"code"`
	Version string   `json:"version"`
	NSFW    int      `json:"nsfw"`
	Sources []Source `json:"sources"`
}

// A package looks like eu.kanade.tachiyomi.extension.all.mangadex:
// the prefix, the language, then the extension name.
var pkgPattern = regexp.MustCompile(`^eu\.kanade\.tachiyomi\.extension\.[a-z]{2,3}\.[a-z0-9]+$`)

func (e Extension) Validate() error {
	if !pkgPattern.MatchString(e.Pkg) {
		return fmt.Errorf("pkg %q is not an extension package", e.Pkg)
	}
	if strings.TrimSpace(e.Name) == "" {
		return fmt.Errorf("%s: empty name", e.Pkg)
	}
	if e.APK == "" || strings.ContainsAny(e.APK, `/\`) {
		return fmt.Errorf("%s: apk must be a file name", e.Pkg)
	}
	if !strings.HasSuffix(e.APK, ".apk") {
		return fmt.Errorf("%s: apk does not end in .apk", e.Pkg)
	}
	parts := strings.Split(e.Version, ".")
	if len(parts) != 3 {
		return fmt.Errorf("%s: version %q is not x.y.z", e.Pkg, e.Version)
	}
	if parts[len(parts)-1] != fmt.Sprint(e.Code) {
		return fmt.Errorf("%s: code %d does not match version %q", e.Pkg, e.Code, e.Version)
	}
	lang := strings.Split(e.Pkg, ".")[4]
	if e.Lang != lang {
		return fmt.Errorf("%s: lang %q does not match the package", e.Pkg, e.Lang)
	}
	if len(e.Sources) == 0 {
		return fmt.Errorf("%s: no sources", e.Pkg)
	}
	for _, s := range e.Sources {
		if strings.TrimSpace(s.Name) == "" || s.ID == "" {
			return fmt.Errorf("%s: a source has no name or id", e.Pkg)
		}
	}
	return nil
}

const good = `{"name":"MangaDex","pkg":"eu.kanade.tachiyomi.extension.all.mangadex",
"apk":"tachiyomi-all.mangadex-v1.4.207.apk","lang":"all","code":207,
"version":"1.4.207","nsfw":0,
"sources":[{"name":"MangaDex","lang":"all","id":"2499283573021220255"}]}`

const bad = `{"name":"MangaDex","pkg":"eu.kanade.tachiyomi.extension.all.mangadex",
"apk":"tachiyomi-all.mangadex-v1.4.207.apk","lang":"en","code":207,
"version":"1.4.207","nsfw":0,
"sources":[{"name":"MangaDex","lang":"all","id":"2499283573021220255"}]}`

func main() {
	var ok Extension
	if err := json.Unmarshal([]byte(good), &ok); err != nil {
		fmt.Println("decode:", err)
		return
	}
	if err := ok.Validate(); err != nil {
		fmt.Println("good:", err)
		return
	}
	fmt.Printf("%s %s (%s), sources: %d\n", ok.Name, ok.Version, ok.Lang, len(ok.Sources))

	var broken Extension
	if err := json.Unmarshal([]byte(bad), &broken); err != nil {
		fmt.Println("decode:", err)
		return
	}
	fmt.Println("bad:", broken.Validate())
}
```

The package name is the strongest field, because it ties together the APK, the class and the language. The version tail repeats the numeric code, so one check catches a mismatched pair. The APK field is a name, and a name with a slash would point outside the repository.

## Run this

```bash
go run main.go
```

## See this

```text
MangaDex 1.4.207 (all), sources: 1
bad: eu.kanade.tachiyomi.extension.all.mangadex: lang "en" does not match the package
```

## How it works

### Step 1: the package name is the identity

`pkgPattern` allows the prefix `eu.kanade.tachiyomi.extension.`, a language of two or three letters, and a lower-case name. The engine looks up the APK and the class from this string. A package such as `com.example.reader` passes no check, and a capital letter stops the match. If the app skips this rule, the engine is asked for a file that no repository holds, and the user sees a download error with no useful text.

### Step 2: the version tail is the code

Android compares versions by an integer, while the display uses a text such as `1.4.207`. `parts[len(parts)-1] != fmt.Sprint(e.Code)` keeps the two in step. A repository can publish a new APK with the same code, and Android then treats the new file as a downgrade. The install fails, or worse, the old file stays and the source keeps a bug that the author fixed.

### Step 3: the APK is a file name, not a path

`strings.ContainsAny(e.APK, "/\\")` rejects a slash, and `strings.HasSuffix(e.APK, ".apk")` rejects a name without the suffix. The engine joins the repository folder and this name, so a value such as `../../other.apk` would read a file outside the repository. A name alone keeps the download inside the folder that the index describes. The engine has no way to tell a repository file from a path, so the name check is the only guard before the download starts.

### Step 4: the language appears twice

`strings.Split(e.Pkg, ".")[4]` takes the language segment from the package, and the check compares it with `e.Lang`. A repository index uses the field to group rows in the source picker. When the two disagree, an English extension shows under Japanese, and the user installs a source that cannot read the titles they wanted. One comparison keeps the picker honest. For The extension manifest, step Step 4: the language appears twice matters because without it the value is wrong and the program fails. ### Step 5: a catalog entry needs a name and an ID

The loop over `e.Sources` rejects an empty name or an empty ID, because the engine shows the first and the app stores the second. A source with no ID appears in the list and fails on the first search, and the user cannot tell whether the site is down or the entry is broken. The check moves that failure to install time, where the message can name the package. A row that cannot name its catalogue is not worth a download, and the install list keeps its meaning when every row is readable.

## Your turn

The app applies the same rules to the engine's reply, because a repository can change after you write your code.

1. Reject an entry whose package does not start with `eu.kanade.tachiyomi.extension.`. **Check:** a fixture with `com.example.reader` returns an error that names the package.
2. Reject an APK value that contains a slash. **Check:** `../x.apk` fails before any request runs.
3. Compare the last version number with `code`. **Check:** `1.4.207` with code `208` fails, and `207` passes.
4. Reject a language that differs from the package segment. **Check:** `...extension.en.mangadex` with `lang: "ja"` fails.

## Check your work

- [ ] The package name follows the extension prefix, language and name.
- [ ] The APK value is a plain file name that ends in `.apk`.
- [ ] The version tail equals `code`.
- [ ] A language mismatch fails before the engine is called.

## If it fails

- **A capital letter passes:** the pattern is case-sensitive; check `e.Pkg` before any lower-casing.
- **`1.4.207` fails against code `207`:** compare strings with `fmt.Sprint`, not the whole version.
- **A nested APK path passes:** `ContainsAny` needs both `/` and `\` in its set.
- **The error does not name the package:** wrap it with `%s` and `e.Pkg`, so the settings screen can show which entry is bad.

## Next

[Lesson 72 ,  The repository index](72-repository-index.md)
