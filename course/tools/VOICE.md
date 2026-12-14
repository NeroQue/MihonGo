# How to write a lesson in this course

This file is the standard for every page under `course/book-*`. Read it before
you edit a lesson. `course/tools/check_voice.py` checks the parts a script can
see. The rest is on you.

## Who reads this

A person who has never programmed. They can open a terminal and type a command.
They cannot read code yet. They do not know what a variable, a function or a
file handle is. By Lesson 80 they have built a manga reader, but at Lesson 12
they have built nothing.

Do not write for a reader who already knows. When you use a word for the first
time, say what it means in the same sentence, then use it again later. A reader
who has to guess stops reading.

## The voice

The rules below come from the writing skill's prose audit
(`scripts/audit_prose_patterns.py`): repeated sentences and openings, stock
phrases, consecutive demonstrative openings, dash punctuation, short
transition-led sentences, formulaic connectives, and one five-word phrase in
three or more sentences. `course/tools/check_voice.py` enforces those patterns,
so they are tested, not only stated. The one exception is single-word overuse:
it is printed as a report because course words like "reader" and "chapter"
repeat on purpose. The indirect-verb pattern is narrowed to its academic sense
(`draw on data`, `draw on evidence`), because this app also draws on a canvas.

- Talk to one person. Use "you". Never "we", never "let us", never "the reader".
- One idea per sentence. Most sentences under 20 words. A long sentence is a
  sign that two ideas are fighting for one line.
- Put the concrete thing first: a file name, a number, an error message, a key
  press. Then explain it.
- Cut every sentence that only announces what comes next. "In this lesson we
  will look at maps" says nothing. Start with the map.
- No hype. A map is not powerful, a store is not robust, a design is not
  elegant. They are either correct or they are not.
- No filler adverbs: simply, just, basically, obviously, clearly, of course,
  actually. If a step is simple, the reader will notice.
- No em dash in prose. Use a full stop, a comma or a colon instead. Lesson
  titles in links keep theirs, and those links live in `**Builds on:**` only.
- Repeat the exact name of a thing every time. Do not rotate synonyms for the
  same value. `chapterV1` is always `chapterV1`.
- Say the cost of a choice when it matters: what breaks, what is slower, what
  the reader must remember.

## Shape of a page

Every lesson has these headings, in this order, spelled exactly like this:

```
# N. Title

**Time:** 45 min
**Builds on:** [Lesson N-1 — Title](the previous lesson file). You need: the two things that matter.

## What you build
## Type this
## Run this
## See this
## How it works
## Your turn
## Check your work
## If it fails
## Next
```

- `## What you build`: three or four short paragraphs. The problem in plain
  words, what the reader will have at the end, and the app file that grows.
  Name the previous lesson's result so the reader knows what they own.
- `## Type this`: explain the one new idea first, then one complete `go`
  program. The program is the lab. It must run as `go run main.go`.
- `## Run this`: one `bash` block with the command.
- `## See this`: one `text` block with the exact output, nothing more.
- `## How it works`: walk through the program in reading order. Small groups of
  lines, then why they are there. This is where a beginner gets unstuck, so it
  is usually the longest section. Use short `###` headings when a program has
  three or more parts. Small `go` fragments are allowed here, but only valid Go
  that gofmt accepts inside a function body.
- `## Your turn`: at least three numbered tasks, or five in Book 9. Each task
  is one change to the app, then one `**Check:**` that proves it worked.
- `## Check your work`: three or more `- [ ]` lines, for Books 1-8. Four or
  more for Book 9. Each line is something the reader can see, not a feeling.
- `## If it fails`: three or more `- **Symptom:** cause and fix` lines, four or
  more for Book 9. Use the real error text the reader will meet.
- `## Next`: one link to the next lesson, or a milestone link at the end of a
  book.

You may add `###` headings inside a section. You may not rename or reorder the
nine headings above.

## Do not write their code

`## Your turn` is the reader's work. It has no code block and no finished
answer. Name the type, the field, the function and the file. Say what the check
prints. Let the reader write the body.

Good:

> 2. Add `chapters map[SeriesID][]Chapter` to `Store` and create it in
>    `NewStore`. Convert each `chapterV1` with the series ID from the JSON.
>    **Check:** the printed chapter count is `2`.

Bad:

> 2. Add this to `store.go`: `s.chapters = make(map[SeriesID][]Chapter)` ...

## The code grows, it does not appear

The reader meets each idea when they need it. A lesson may use only Go that an
earlier lesson taught.

| Lesson | First allowed |
|---|---|
| 3 | `fmt.Println` |
| 4 | variables, `:=`, basic types |
| 5 | functions, parameters, return values |
| 6 | `if`, `switch`, `error` |
| 7 | slices, `for`, `range` |
| 8 | `struct`, composite literals |
| 9 | methods, pointer receivers |
| 10 | packages, exported names |
| 11 | files, `os` |
| 12 | `encoding/json` |
| 13 | `testing` |
| 14 | `interface` |
| 15 | `go`, channels |
| 16 | `context`, `net/http` |
| 17 | Fyne |

Rules that follow from the table:

- Do not add a type, a field or a helper because a later lesson will need it.
  Add it in the lesson that uses it.
- Do not build an abstraction for one caller. Lesson 39 introduces the source
  interface because two sources exist by then. Before that, a function is
  enough.
- Do not leave a TODO, a stub or an unused variable "for later".
- The lab program is small and whole. It shows the new idea and nothing else.
  The app file in `## What you build` is where the real code accumulates.

## Numbers and output

- `## See this` must match the program's output byte for byte.
- Prefer output the reader can check by eye: counts, names, `true`/`false`.
- Do not print timestamps, temporary paths or map order. Sort before you print.
- If the program reads a file, create that file inside the program so the
  command stays one line.

## Length and depth

The checker sets the floor. These are the numbers it fails on:

| Part | Floor | Aim for |
|---|---|---|
| Words after `## Type this` and before the code | 120 | 150 to 220 |
| Words in `## How it works` | 340 | 400 to 600 |
| Words in one named step | 60 | 80 to 120 |
| Numbered tasks in `## Your turn` | 4 (5 in Book 9) | 4 to 6 |

Every step needs three things: the lines or names it is about, in backticks;
the reason the choice exists; and what goes wrong at that point if the reader
takes the easy path. A step that only says what the code does is not finished.

The lead-in needs two things: every type and method the program declares, so
nothing is met for the first time in code; and one sentence that says what
breaks without this idea.

Keep the whole file under 250 lines. The hard limit is 260, checked by
`course/tools/check_lessons.py`.

## What not to touch

- The lesson number and title. They are in `course/lessons.json` and
  `course/improvements.json`.
- The `**Time:**` value. It is copied into the book README, the course map and
  `START-HERE.md`.
- The `**Builds on:**` link target. Only earlier lessons are allowed.
- The app file paths. Every `internal/...` or `cmd/...` path in backticks must
  exist under `course/app`.
- Any other file. Edit only the lessons you were given.

## Check before you report

```bash
cd /workspace/chats/cdb5061ce257a04ee6adf593
export PATH="$HOME/toolchain/go/bin:$PATH"
python3 course/tools/check_voice.py <your lesson numbers>
```

Then copy the `## Type this` program into `/tmp/NN/main.go`, run
`gofmt -l main.go`, `go run main.go`, and compare with `## See this`.

## The writing skill, rule by rule

The anti-AI-writing source for this course is `academic-writing-skills`, and the
rules come from its `scripts/audit_prose_patterns.py`. Each rule has a checker
in `course/tools/check_voice.py`:

| Skill rule | What it reports | In check_voice.py |
|---|---|---|
| PROSE001 | the same sentence twice | `scan_voice`, compared across all 105 lessons |
| PROSE002 | one four-word opening three times | `scan_voice`, `openings` |
| PROSE003 | stock or discouraged phrase | `scan_voice`, `STOCK` list |
| PROSE004 | one five-word phrase in three sentences | `scan_voice`, `grams` |
| PROSE005 | one content word above 2% of the page | `overuse`, printed with the lesson number |
| PROSE006 | two demonstrative openings in a row | `scan_voice`, `DEICTIC` run |
| PROSE007 | dash punctuation | `scan_voice`, the em-dash test |
| PROSE008 | suspended compound, `subgroup- and topic-specific` | `scan_voice`, `suspended compound` |
| PROSE009 | a short sentence that only carries a transition | `scan_voice`, `TRANSITION_OPENERS` |
| PROSE010 | four hyphenated compounds in one sentence | `scan_voice`, `dense hyphenation` |
| PROSE011 | a registered open compound written with a hyphen | `scan_voice`, read from `style-profile.json` |
| PROSE012 | `Beyond X,` or the indirect verb `draw on` | `scan_voice`, narrowed to the academic sense |

Two differences are deliberate and tested:

- PROSE005 is reported, not failed. The skill calls it a candidate, and course
  words such as "reader" and "chapter" repeat on purpose. The report names the
  lesson and the count, so a real outlier is still visible.
- PROSE011 reads `course/tools/style-profile.json`. The course registers
  `use case` in the open form; add a compound there and a hyphenated use fails.

The three rules that were ported last live in `course/tools/voice_rules.py`, so
the checker and the test call the same code. Run this to see them reject a
violation and accept clean prose:

```bash
python3 course/tools/test_voice_rules.py
```
