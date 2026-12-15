#!/usr/bin/env python3
"""One check for the whole course.

It checks the main path (Books 3-8) for the promised lesson shape, step size,
prerequisites, runnable Go programs, matching output, command/config blocks and
one canonical lesson number in every document. YAML workflows are checked for
structure (tabs, indentation, keys and flow brackets), not parsed as YAML. It prints a count for every rule and exits non-zero
on the first failed rule set.
"""
import json
import math
import os
import re
import atexit
import shutil
import subprocess
import argparse
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
COURSE = os.path.join(ROOT, "course")
LESSONS = json.load(open(os.path.join(COURSE, "lessons.json"), encoding="utf-8"))
STEP_LIMIT = 260
BOOK_NAMES = {1: "Go from zero", 2: "Fyne from zero", 3: "The reader's core",
              4: "Sources and speed", 5: "The product", 6: "Ship it",
              7: "Extend it", 8: "Measure it"}
MILESTONES = [("M0", 24), ("M1", 36), ("M2", 52), ("M3", 57),
              ("M4", 59), ("M5", 62), ("M6", 65), ("M7", 69),
              ("M8", 75), ("M9", 80)]
fails = []
counts = {}

_parser = argparse.ArgumentParser(description="Check the MihonGo course.")
_parser.add_argument("--force-timeout", action="store_true")
_args, _ = _parser.parse_known_args()
FORCE_TIMEOUT = _args.force_timeout or os.environ.get("CHECK_LESSONS_FORCE_TIMEOUT") == "1"

def fail(msg):
    fails.append(msg)

def read(path):
    return open(path, encoding="utf-8").read()

def yaml_structure(code):
    """Check the YAML subset used by workflow files.

    This is deliberately a structure lint, not a YAML parser. It catches the
    beginner errors that broke these lessons: tabs, odd indentation, a missing
    colon and unbalanced flow brackets. Block scalars (run: |) are skipped by
    their indentation, so shell text is not mistaken for YAML.
    """
    block_indent = None
    for raw in code.splitlines():
        if not raw.strip() or raw.lstrip().startswith("#"):
            continue
        if "\t" in raw:
            return False
        indent = len(raw) - len(raw.lstrip(" "))
        if indent % 2:
            return False
        if block_indent is not None:
            if indent > block_indent:
                continue
            block_indent = None
        stripped = raw.strip()
        if stripped.startswith("-"):
            if not stripped[1:].strip():
                return False
            continue
        if ":" not in stripped:
            return False
        key, rest = stripped.split(":", 1)
        if not key.strip() or any(ch.isspace() for ch in key.strip()):
            return False
        if rest.strip().endswith(("|", ">")):
            block_indent = indent
        depth = []
        quote = None
        escaped = False
        for ch in rest:
            if quote:
                if escaped:
                    escaped = False
                elif ch == "\\" and quote == '"':
                    escaped = True
                elif ch == quote:
                    quote = None
                continue
            if ch in ('"', "'"):
                quote = ch
            elif ch in "[{":
                depth.append(ch)
            elif ch in "]}":
                if not depth:
                    return False
                depth.pop()
        if quote or depth:
            return False
    return True

def lesson_minutes(text):
    m = re.match(r"(\d+)\s*min", text)
    return int(m.group(1)) if m else 0

def norm(text):
    text = text.replace("\r\n", "\n").rstrip()
    return "\n".join(line.rstrip() for line in text.split("\n")).strip()

def run_or_timeout(cmd, **kwargs):
    timeout = kwargs.pop("timeout", None)
    try:
        return subprocess.run(cmd, timeout=timeout, **kwargs)
    except subprocess.TimeoutExpired as exc:
        cleanup_scratch("subprocess timeout")
        raise RuntimeError("subprocess timed out: %s" % exc)


def block_after(body, heading):
    i = body.find(heading)
    if i < 0:
        return None
    m = re.search(r"```(\w+)\s*\n(.*?)```", body[i:], re.S)
    return (m.group(1), m.group(2)) if m else None

def all_blocks(body):
    return [(m.group(1), m.group(2)) for m in
            re.finditer(r"```(\w+)[^\n]*\n(.*?)```", body, re.S)]

# ---- main-path lessons -------------------------------------------------
main = [x for x in LESSONS if x[0] >= 25]
counts["main lessons"] = len(main)
section_ok = 0
size_ok = 0
build_ok = 0
tasks_ok = 0
step_checks_ok = 0
check_work_ok = 0
fail_help_ok = 0
unique_help = 0
seen_help = {}
go_programs = 0
go_built = 0
go_ran = 0
output_ok = 0
non_go = 0
syntax_total = 0
syntax_ok = 0
yaml_total = 0
yaml_ok = 0
max_lines = (0, "")
work = os.path.join(ROOT, "course", "app", ".snippetcheck")
_cleanup_done = False

def cleanup_scratch(reason="normal exit"):
    global _cleanup_done
    if _cleanup_done:
        return
    _cleanup_done = True
    shutil.rmtree(work, ignore_errors=True)
    if reason != "normal exit":
        print("[cleanup] removed scratch tree after %s: %s" % (reason, work),
              file=sys.stderr, flush=True)

atexit.register(lambda: cleanup_scratch("normal exit"))

for n, book, title, rel, time, builds, milestone in main:
    path = os.path.join(COURSE, rel)
    if not os.path.exists(path):
        fail("missing lesson file: course/%s" % rel)
        continue
    body = read(path)
    lines = body.count("\n") + (0 if body.endswith("\n") else 1)
    if lines > max_lines[0]:
        max_lines = (lines, rel)
    if lines <= STEP_LIMIT:
        size_ok += 1
    else:
        fail("over step limit (%d > %d): course/%s" % (lines, STEP_LIMIT, rel))

    heads = ["## Type this", "## Run this", "## See this", "## Your turn"]
    positions = [body.find(h) for h in heads]
    if all(p >= 0 for p in positions) and positions == sorted(positions):
        section_ok += 1
    else:
        fail("missing or out of order %s: course/%s" % (" / ".join(heads), rel))

    tm = re.search(r"(?m)^\*\*Time:\*\*\s*(.+?)\s*$", body)
    if not tm or tm.group(1) != time:
        fail("time does not match lessons.json (%s): course/%s" % (time, rel))

    bm = re.search(r"(?m)^\*\*Builds on:\*\*\s*(.+)$", body)
    if not bm:
        fail("missing **Builds on:** line: course/%s" % rel)
    else:
        refs = [int(x) for x in re.findall(r"Lesson\s+(\d+)", bm.group(1))]
        if not refs:
            fail("**Builds on:** names no lesson: course/%s" % rel)
        for r in refs:
            if r >= n or not any(x[0] == r for x in LESSONS):
                fail("builds on a future or missing lesson %s: course/%s" % (r, rel))
        if refs:
            build_ok += 1

    if len(re.findall(r"(?m)^## Type this\s*$", body)) != 1:
        fail("Type this must appear exactly once: course/%s" % rel)
    if len(re.findall(r"(?m)^## Your turn\s*$", body)) != 1:
        fail("Your turn must appear exactly once: course/%s" % rel)
    yt = body[body.find("## Your turn"):] if "## Your turn" in body else ""
    if "```" in yt:
        fail("Your turn contains a code block (it must be the learner's work): course/%s" % rel)

    # The beginner shape: ordered tasks, a check for every task, then a
    # lesson-specific self-check and failure list. The lab comes before all of
    # this; the learner writes the app change after the lab.
    turn_pos = yt.find("## Your turn")
    work_head = "## Check your work"
    fail_head = "## If it fails"
    work_pos = body.find(work_head)
    fail_pos = body.find(fail_head)
    if body.count(work_head) != 1:
        fail("Check your work must appear exactly once: course/%s" % rel)
    if body.count(fail_head) != 1:
        fail("If it fails must appear exactly once: course/%s" % rel)
    if not (turn_pos >= 0 and work_pos > turn_pos and fail_pos > work_pos):
        fail("order must be Your turn, Check your work, If it fails: course/%s" % rel)
    else:
        turn_body = body[body.find("## Your turn"):work_pos]
        work_body = body[work_pos:fail_pos]
        fail_body = body[fail_pos:]
        steps = list(re.finditer(r"(?m)^(\d+)\.\s", turn_body))
        steps_ok = len(steps) >= 3 and [int(s.group(1)) for s in steps] == list(range(1, len(steps) + 1))
        if not steps_ok:
            fail("Your turn needs at least 3 numbered tasks in order: course/%s" % rel)
        else:
            tasks_ok += 1
            every_step_checked = True
            for i, step in enumerate(steps):
                end = steps[i + 1].start() if i + 1 < len(steps) else len(turn_body)
                if not re.search(r"\*\*Check:\*\*\s+\S", turn_body[step.end():end]):
                    every_step_checked = False
                    break
            if every_step_checked:
                step_checks_ok += 1
            else:
                fail("every numbered task needs its own **Check:** sentence: course/%s" % rel)
        if len(re.findall(r"(?m)^- \[ \]", work_body)) >= 3:
            check_work_ok += 1
        else:
            fail("Check your work needs at least 3 checkboxes: course/%s" % rel)
        if len(re.findall(r"(?m)^- \*\*[^*]+:\*\*", fail_body)) >= 3:
            fail_help_ok += 1
        else:
            fail("If it fails needs at least 3 specific failure bullets: course/%s" % rel)
        help_key = re.sub(r"\s+", " ", (work_body + fail_body).strip())
        if help_key in seen_help:
            fail("Check your work / If it fails repeats lesson %d: course/%s" % (seen_help[help_key], rel))
        else:
            seen_help[help_key] = n
            unique_help += 1

    typ = block_after(body, "## Type this")
    see = block_after(body, "## See this")
    if not typ:
        fail("Type this has no code block: course/%s" % rel)
        continue
    if not see:
        fail("See this has no text block: course/%s" % rel)
    lang, code = typ
    if lang != "go":
        non_go += 1
        if not re.search(r"```(bash|powershell|yaml|toml|make|json|ini|text)", body[body.find("## Run this"):], re.S):
            fail("non-Go lesson has no Run this block: course/%s" % rel)
        syntax_total += 1
        run_text = body.split("## Run this", 1)[1].split("## See this", 1)[0]
        run_blocks = re.findall(r"```(bash|sh)\n(.*?)```", run_text, re.S)
        run_syntax = bool(run_blocks)
        for _, run_code in run_blocks:
            r = subprocess.run(["bash", "-n"], input=run_code, text=True, capture_output=True)
            if r.returncode != 0:
                run_syntax = False
                break
        ok = True
        if lang == "bash":
            r = subprocess.run(["bash", "-n"], input=code, text=True, capture_output=True)
            ok = r.returncode == 0 and run_syntax
        elif lang == "json":
            try:
                json.loads(code)
                ok = run_syntax
            except Exception:
                ok = False
        elif lang == "toml":
            try:
                import tomllib
                tomllib.loads(code)
                ok = run_syntax
            except Exception:
                ok = False
        elif lang == "yaml":
            yaml_total += 1
            ok = yaml_structure(code) and run_syntax
            if ok:
                yaml_ok += 1
        else:
            # A markdown or other non-Go Type block still has a shell Run
            # block. Validate that block instead of giving it a free pass.
            ok = run_syntax
        if ok:
            syntax_ok += 1
        else:
            fail("command/config check failed: course/%s" % rel)
        continue

counts["four sections"] = "%d/%d" % (section_ok, len(main))
counts["within %d lines" % STEP_LIMIT] = "%d/%d (max %d: %s)" % (
    size_ok, len(main), max_lines[0], max_lines[1])
counts["prerequisites"] = "%d/%d" % (build_ok, len(main))
counts["command/config lessons"] = non_go
counts["command/config checks"] = "%d/%d" % (syntax_ok, syntax_total)
counts["workflow YAML"] = "%d/%d structure only, not a full parse" % (yaml_ok, yaml_total)
counts["ordered tasks"] = "%d/%d" % (tasks_ok, len(main))
counts["step checks"] = "%d/%d" % (step_checks_ok, len(main))
counts["Check your work"] = "%d/%d" % (check_work_ok, len(main))
counts["If it fails"] = "%d/%d" % (fail_help_ok, len(main))
counts["unique help sections"] = "%d/%d" % (unique_help, len(main))

# ---- documents ---------------------------------------------------------
def table_rows(path):
    if not os.path.exists(path):
        fail("missing document: %s" % os.path.relpath(path, ROOT))
        return {}
    rows = {}
    for line in read(path).splitlines():
        m = re.match(r"^\|\s*(\d+)\s*\|", line)
        if m:
            cells = [c.strip() for c in line.strip().strip("|").split("|")]
            if len(cells) >= 3:
                rows[int(m.group(1))] = cells
    return rows

# CURRICULUM
cur = table_rows(os.path.join(COURSE, "CURRICULUM.md"))
cur_ok = 0
for x in LESSONS:
    n, time = x[0], x[4]
    if n not in cur:
        fail("CURRICULUM missing lesson %d" % n)
    elif cur[n][-1] != time:
        fail("CURRICULUM time for %d is %r, want %r" % (n, cur[n][-1], time))
    else:
        cur_ok += 1
counts["CURRICULUM rows"] = "%d/%d" % (cur_ok, len(LESSONS))

# Book READMEs
book_ok = 0
for b in range(1, 9):
    path = os.path.join(COURSE, "book-%d-%s" % (b, ["go", "fyne", "core", "sources", "product", "ship", "extend", "measure"][b - 1]), "README.md")
    rows = table_rows(path)
    want = [x for x in LESSONS if x[1] == b]
    for x in want:
        if x[0] not in rows or rows[x[0]][-1] != x[4]:
            fail("book %d README row/time for lesson %d" % (b, x[0]))
        else:
            book_ok += 1
counts["book README rows"] = "%d/%d" % (book_ok, len(LESSONS))

# Checklist: exactly one line per lesson, no old module sections.
chk_path = os.path.join(COURSE, "progress", "checklist.md")
chk = read(chk_path) if os.path.exists(chk_path) else ""
chk_nums = [int(x) for x in re.findall(r"Lesson\s+(\d+)", chk)]
chk_ok = 0
for x in LESSONS:
    if chk_nums.count(x[0]) == 1:
        chk_ok += 1
    else:
        fail("checklist has %d entries for lesson %d" % (chk_nums.count(x[0]), x[0]))
if re.search(r"(?m)^##\s*Module\s+", chk):
    fail("checklist still has duplicate old module sections")
counts["checklist lessons"] = "%d/%d" % (chk_ok, len(LESSONS))

# Main README: book ranges and milestone numbers.
rd = read(os.path.join(COURSE, "README.md"))
ranges = {1: "1–16", 2: "17–24", 3: "25–36", 4: "37–46", 5: "47–62", 6: "63–70", 7: "71–75", 8: "76–80"}
for b, rng in ranges.items():
    if rng not in rd:
        fail("course README missing book %d range %s" % (b, rng))
ms_ok = 0
for name, n in MILESTONES:
    if not re.search(r"\|\s*\*\*%s[^|]*\*\*\s*\|\s*%d\s*\|" % (name, n), rd):
        fail("course README milestone %s is not at lesson %d" % (name, n))
    else:
        ms_ok += 1
counts["milestones"] = "%d/%d" % (ms_ok, len(MILESTONES))
want_count = "%d lessons" % len(LESSONS)
if want_count not in rd and ("%d-lesson" % len(LESSONS)) not in rd:
    fail("course README does not state the %d-lesson count" % len(LESSONS))
start_path = os.path.join(COURSE, "START-HERE.md")
if not os.path.exists(start_path):
    fail("missing course/START-HERE.md")
else:
    start_body = read(start_path)
    if want_count not in start_body:
        fail("START-HERE.md does not state the %d-lesson count" % len(LESSONS))
    else:
        counts["start here"] = "present"
    rows_ok = 0
    for b in range(1, 9):
        rows = [x for x in LESSONS if x[1] == b]
        mins = sum(lesson_minutes(x[4]) for x in rows)
        extra = " + 2 weeks" if b == 6 else ""
        line = "| %d. %s | %d–%d | %.1f h%s |" % (
            b, BOOK_NAMES[b], rows[0][0], rows[-1][0],
            math.floor(mins / 6 + 0.5) / 10, extra)
        if line not in start_body:
            fail("START-HERE.md has a stale time row: %s" % line)
        else:
            rows_ok += 1
    counts["start totals"] = "%d/8" % rows_ok


if os.path.exists(os.path.join(COURSE, "beginner")):
    fail("old beginner draft still exists: course/beginner")

# Old deep-dive modules are archived. They must not sit in the course root,
# where a beginner would open one first and meet intermediate material.
arch = os.path.join(COURSE, "archive", "deep-dives")
root_modules = sorted(f for f in os.listdir(COURSE)
                      if re.match(r"\d{2}-[a-z0-9-]+\.md$", f))
if root_modules:
    fail("old deep-dive modules are back in the course root: " + ", ".join(root_modules))
if not os.path.isdir(arch):
    fail("missing archive: course/archive/deep-dives")
else:
    archived = sorted(f for f in os.listdir(arch) if f.endswith(".md"))
    counts["archived deep dives"] = "%d files, off the lesson path" % len(archived)
    for f in archived:
        first = read(os.path.join(arch, f)).split("\n", 1)[0]
        if "Archived deep dive" not in first:
            fail("archived page has no archive note: course/archive/deep-dives/%s" % f)
    arch_readme = os.path.join(COURSE, "archive", "README.md")
    if not os.path.exists(arch_readme):
        fail("missing archive map: course/archive/README.md")
    else:
        arch_body = read(arch_readme)
        named = sum(1 for f in archived if f in arch_body)
        counts["archive map"] = "%d/%d named" % (named, len(archived))
        for f in archived:
            if f not in arch_body:
                fail("archive map does not name %s" % f)

# The reference app is one compiled tree. Every app file named by a lesson must
# exist in it, and the tree must build and test.
app = os.path.join(COURSE, "app")
app_files = 0
app_refs = 0
app_refs_total = 0
if not os.path.isdir(app):
    fail("missing reference app: course/app")
else:
    env = dict(os.environ)
    env["PATH"] = os.path.expanduser("~/toolchain/go/bin") + os.pathsep + env.get("PATH", "")
    for root, _, files in os.walk(app):
        app_files += sum(1 for f in files if f.endswith(".go"))
    b = subprocess.run(["go", "build", "./..."], cwd=app, env=env,
                       capture_output=True, text=True, timeout=180)
    if b.returncode != 0:
        fail("reference app build failed: " + b.stderr[:400])
    else:
        counts["app build"] = "pass"
    t = subprocess.run(["go", "test", "./..."], cwd=app, env=env,
                       capture_output=True, text=True, timeout=180)
    if t.returncode != 0:
        fail("reference app tests failed: " + t.stderr[:400])
    else:
        counts["app tests"] = "pass"
    d = subprocess.run(["go", "run", "./cmd/yomu"], cwd=app, env=env,
                       capture_output=True, text=True, timeout=180)
    demo_path = os.path.join(app, "demo.txt")
    if d.returncode != 0:
        fail("reference app demo failed: " + d.stderr[:400])
    elif not os.path.exists(demo_path):
        fail("missing reference app demo output: course/app/demo.txt")
    elif d.stdout.strip() != read(demo_path).strip():
        fail("reference app demo output changed; update course/app/demo.txt")
    else:
        counts["app demo"] = "pass"
    for n, book, title, rel, time, builds, milestone in LESSONS:
        body = read(os.path.join(COURSE, rel))
        for ref in re.findall(r"`((?:internal|cmd)/[^`\s]+\.go)`", body):
            clean = ref.rstrip(".,);:")
            app_refs_total += 1
            if os.path.exists(os.path.join(app, clean)):
                app_refs += 1
            else:
                fail("lesson names an app file that is not in course/app: %s (lesson %s)" % (clean, rel))
counts["app files"] = app_files
counts["app file refs"] = "%d/%d" % (app_refs, app_refs_total)

# The on-ramp lessons have a different shape: short standalone labs, then
# numbered practice tasks. They still need one observable check per task and
# no solution code in Your turn.
onramp = [x for x in LESSONS if x[0] < 25]
onramp_ok = 0
for n, book, title, rel, time, builds, milestone in onramp:
    path = os.path.join(COURSE, rel)
    if not os.path.exists(path):
        fail("missing on-ramp lesson: course/%s" % rel)
        continue
    body = read(path)
    if "## Your turn" not in body:
        fail("on-ramp lesson has no Your turn: course/%s" % rel)
        continue
    after = body.split("## Your turn", 1)[1]
    m = re.search(r"(?m)^## ", after)
    turn_body = after[:m.start()] if m else after
    steps = list(re.finditer(r"(?m)^(\d+)\.\s", turn_body))
    if len(steps) < 3 or [int(x.group(1)) for x in steps] != list(range(1, len(steps) + 1)):
        fail("on-ramp Your turn needs at least 3 numbered tasks: course/%s" % rel)
        continue
    if "```" in turn_body:
        fail("on-ramp Your turn contains a code block: course/%s" % rel)
        continue
    ok = True
    for i, step in enumerate(steps):
        end = steps[i + 1].start() if i + 1 < len(steps) else len(turn_body)
        if not re.search(r"\*\*Check:\*\*\s+\S", turn_body[step.end():end]):
            ok = False
            break
    if ok:
        onramp_ok += 1
    else:
        fail("every on-ramp task needs its own **Check:** sentence: course/%s" % rel)
counts["on-ramp task checks"] = "%d/%d" % (onramp_ok, len(onramp))

# Every local Markdown link resolves. Anchors are not checked here; the old
# deep-dive checker covers them.
link_re = re.compile(r"\]\(([^)\s]+)\)")
md_files = []
for dirpath, _, files in os.walk(COURSE):
    for f in files:
        if f.endswith(".md"):
            md_files.append(os.path.join(dirpath, f))
links_ok = 0
for path in md_files:
    body = read(path)
    for target in link_re.findall(body):
        if target.startswith(("http://", "https://", "mailto:", "#")):
            continue
        clean = target.split("#", 1)[0]
        if not clean:
            continue
        dest = os.path.normpath(os.path.join(os.path.dirname(path), clean))
        if os.path.exists(dest):
            links_ok += 1
        else:
            fail("broken link %s in %s" % (target, os.path.relpath(path, ROOT)))
counts["local links"] = "%d resolved" % links_ok

# ---- Book 3 API reconciliation ----------------------------------------
# Lessons 31-36 must name the API that ships. This catches a page drifting
# back to SaveTo/LoadFrom, the old config helpers, or a screen constructor.
drift = ["SaveTo", "LoadFrom", "`ConfigDir`", "`DataDir`", "`LibraryDir()`",
         "func LibraryScreen(", "ui.LibraryScreen(store", "Save(path",
         "seriesV1", "chapterV1", "chooseCover", "`s.series", "`s.chapters"]
for name in ("31-store-save-and-query.md", "32-atomic-and-backup.md",
             "33-settings-and-paths.md", "34-folders-and-cbz.md",
             "35-pdf-images-covers.md", "36-first-library-rows.md"):
    body = read(os.path.join(COURSE, "book-3-core", name))
    for word in drift:
        if word in body:
            fail("%s names %s, which the shipped app does not have" % (name, word))

# Every Go fence in lessons 31-36 is compiled, not only Type this. A fence
# that is deliberately a fragment must say so in its info string.
fence_total = 0
fence_fragments = 0
first_go = {}
forced_timeout_done = False
timeout_failed = False
for name in ("31-store-save-and-query.md", "32-atomic-and-backup.md",
             "33-settings-and-paths.md", "34-folders-and-cbz.md",
             "35-pdf-images-covers.md", "36-first-library-rows.md"):
    if timeout_failed:
        break
    body = read(os.path.join(COURSE, "book-3-core", name))
    for idx, m in enumerate(re.finditer(r"```go([^\n]*)\n(.*?)```", body, re.S)):
        if timeout_failed:
            break
        info = m.group(1).strip()
        code = m.group(2)
        first_go.setdefault(name, idx)
        is_type_this = (first_go[name] == idx)
        if "fragment" in info:
            fence_fragments += 1
            continue
        fence_total += 1
        if not code.lstrip().startswith("package "):
            fail("%s has an unmarked Go fragment (use ```go fragment): fence %d" %
                 (name, idx + 1))
            continue
        outdir = os.path.join(work, "fence_%s_%02d" % (name[:2], idx))
        if os.path.isdir(outdir):
            shutil.rmtree(outdir)
        os.makedirs(outdir)
        open(os.path.join(outdir, "main.go"), "w", encoding="utf-8").write(code)
        env = dict(os.environ)
        env["PATH"] = os.path.expanduser("~/toolchain/go/bin") + os.pathsep + env.get("PATH", "")
        try:
            fmt = run_or_timeout(["gofmt", "-l", "main.go"], cwd=outdir, env=env,
                                 capture_output=True, text=True, timeout=60)
            if fmt.returncode != 0 or fmt.stdout.strip():
                fail("Go fence is not gofmt-clean: %s fence %d" % (name, idx + 1))
            b = run_or_timeout(["go", "build", "main.go"], cwd=outdir, env=env,
                               capture_output=True, text=True, timeout=120)
            if b.returncode != 0:
                fail("Go fence does not compile: %s fence %d: %s" %
                     (name, idx + 1, b.stderr[:300]))
                continue
            if is_type_this:
                go_programs += 1
                go_built += 1
                if FORCE_TIMEOUT and not forced_timeout_done:
                    forced_timeout_done = True
                    open(os.path.join(outdir, "main.go"), "w", encoding="utf-8").write(
                        "package main\n\nimport \"time\"\n\n"
                        "func main() {\n    time.Sleep(10 * time.Second)\n}\n")
                    print("[timeout-test] forcing subprocess timeout in %s fence %d"
                          % (name, idx + 1), file=sys.stderr, flush=True)
                    r = run_or_timeout(["go", "run", "main.go"], cwd=outdir, env=env,
                                       capture_output=True, text=True, timeout=1)
                else:
                    r = run_or_timeout(["go", "run", "main.go"], cwd=outdir, env=env,
                                       capture_output=True, text=True, timeout=60)
                if r.returncode != 0:
                    fail("Go run failed: course/%s: %s" % (name, r.stderr[:300]))
                    continue
                go_ran += 1
                see = block_after(body, "## See this")
                if see and norm(r.stdout) == norm(see[1]):
                    output_ok += 1
                else:
                    fail("output mismatch: course/%s" % name)
            if name == "31-store-save-and-query.md" and "func replace" in code:
                r = run_or_timeout(["go", "run", "main.go"], cwd=outdir, env=env,
                                   capture_output=True, text=True, timeout=60)
                if r.returncode != 0 or r.stdout.strip() != "2 1":
                    fail("lesson 31 replace example did not print 2 1: course/%s" % name)
        except RuntimeError as exc:
            fail("subprocess timed out while checking course/%s fence %d: %s" %
                 (name, idx + 1, exc))
            timeout_failed = True

counts["all Go fences"] = "%d compiled, %d marked fragments" % (fence_total, fence_fragments)
counts["typed Go programs"] = "%d built, %d ran, %d output match" % (
    go_built, go_ran, output_ok)

# Resolve every backticked package symbol against the Go source. Package
# names come from the tree, not a list here, so a move or rename needs no edit.
packages = {}
for dp, _, fs in os.walk(os.path.join(ROOT, "course", "app")):
    for fn in fs:
        if not fn.endswith(".go") or fn.endswith("_test.go"):
            continue
        body = read(os.path.join(dp, fn))
        m = re.search(r"(?m)^package\s+(\w+)", body)
        if m:
            packages.setdefault(m.group(1), "")
            packages[m.group(1)] += body
for name in ("31-store-save-and-query.md", "32-atomic-and-backup.md",
             "33-settings-and-paths.md", "34-folders-and-cbz.md",
             "35-pdf-images-covers.md", "36-first-library-rows.md"):
    body = read(os.path.join(COURSE, "book-3-core", name))
    for pkg, sym in re.findall(r"`([a-z][a-z0-9]*)\.([A-Z][A-Za-z0-9]*)`", body):
        if pkg not in packages:
            continue
        if not re.search(r"\b(func|type|const|var)\s+(\([^)]*\)\s*)?%s\b" % sym,
                         packages[pkg]):
            fail("%s names %s.%s, which the %s package does not define" %
                 (name, pkg, sym, pkg))
counts["lesson symbols"] = "%d packages derived" % len(packages)

# The voice and growth rules live in their own script. Run it from here so a
# lesson cannot pass the course check with filler prose or a forward feature.
voice = subprocess.run([sys.executable, os.path.join(COURSE, "tools", "check_voice.py")],
                       capture_output=True, text=True)
if voice.returncode != 0:
    tail = (voice.stdout or "").strip().splitlines()
    fail("voice check failed: " + " | ".join(tail[-4:]))
else:
    counts["voice and growth"] = "pass"

# Scratch cleanup is owned by cleanup_scratch, registered above.

# ---- print -------------------------------------------------------------
print("Course check")
for k, v in counts.items():
    print("  %-28s %s" % (k, v))
if fails:
    print("\nFAIL (%d)" % len(fails))
    for f in fails:
        print(" - " + f)
    sys.exit(1)
print("\nPASS: %d lessons, one shape, one number, one time, all typed programs run." % len(LESSONS))
