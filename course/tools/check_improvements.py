#!/usr/bin/env python3
"""Check the optional Book 9 feature lessons.

Book 9 is separate from the 80-lesson core path. This check proves the 25
feature lessons have the same teaching shape, run their Go labs, print the
output they promise, and appear in the book README, course map and checklist.
It does not change the core counts in check_lessons.py.
"""
import json
import os
import re
import shutil
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
COURSE = os.path.join(ROOT, "course")
ITEMS = json.load(open(os.path.join(COURSE, "improvements.json"), encoding="utf-8"))
LIMIT = 260
fails = []
counts = {}

def fail(msg):
    fails.append(msg)

def read(path):
    return open(path, encoding="utf-8").read()

def norm(text):
    return "\n".join(x.rstrip() for x in text.replace("\r\n", "\n").split("\n")).strip()

def blocks(text):
    return [(m.group(1), m.group(2)) for m in re.finditer(r"```(\w+)[^\n]*\n(.*?)```", text, re.S)]

def block_after(body, heading):
    i = body.find(heading)
    if i < 0:
        return None
    m = re.search(r"```(\w+)\s*\n(.*?)```", body[i:], re.S)
    return (m.group(1), m.group(2)) if m else None

work = os.path.join(ROOT, "snippetcheck", "improvement-labs")
if os.path.isdir(work):
    shutil.rmtree(work)
os.makedirs(work)

shape_ok = 0
tasks_ok = 0
checks_ok = 0
boxes_ok = 0
fails_ok = 0
unique_ok = 0
labs_ok = 0
max_lines = (0, "")
seen_help = {}
titles = set()
app_refs = 0
app_refs_ok = 0

for item in ITEMS:
    n = item["n"]
    rel = item["file"]
    path = os.path.join(COURSE, rel)
    if not os.path.exists(path):
        fail("missing feature lesson: course/%s" % rel)
        continue
    body = read(path)
    lines = body.count("\n") + (0 if body.endswith("\n") else 1)
    if lines > LIMIT:
        fail("feature lesson over %d lines (%d): course/%s" % (LIMIT, lines, rel))
    if lines > max_lines[0]:
        max_lines = (lines, rel)

    title = re.search(r"(?m)^# (\d+)\. (.+)$", body)
    if not title or int(title.group(1)) != n or title.group(2).strip() != item["title"]:
        fail("title or number does not match improvements.json: course/%s" % rel)
    elif title.group(2).strip() in titles:
        fail("duplicate feature title: %s" % title.group(2))
    else:
        titles.add(title.group(2).strip())

    tm = re.search(r"(?m)^\*\*Time:\*\* (.+)$", body)
    if not tm or tm.group(1).strip() != item["time"]:
        fail("time does not match improvements.json: course/%s" % rel)

    bm = re.search(r"(?m)^\*\*Builds on:\*\* (.+)$", body)
    refs = [int(x) for x in re.findall(r"Lesson\s+(\d+)", bm.group(1))] if bm else []
    if not refs:
        fail("missing or empty **Builds on:** line: course/%s" % rel)
    for r in refs:
        if r >= n:
            fail("feature lesson builds on future lesson %d: course/%s" % (r, rel))

    heads = ["## Type this", "## Run this", "## See this", "## Your turn"]
    pos = [body.find(h) for h in heads]
    work_head = "## Check your work"
    fail_head = "## If it fails"
    work_pos = body.find(work_head)
    fail_pos = body.find(fail_head)
    if not all(p >= 0 for p in pos) or pos != sorted(pos) or not (pos[-1] < work_pos < fail_pos):
        fail("six sections missing or out of order: course/%s" % rel)
        continue
    shape_ok += 1

    turn = body[pos[3]:work_pos]
    if "```" in turn:
        fail("Your turn contains a code block: course/%s" % rel)
    steps = list(re.finditer(r"(?m)^(\d+)\.\s", turn))
    if len(steps) < 5 or [int(s.group(1)) for s in steps] != list(range(1, len(steps) + 1)):
        fail("feature Your turn needs at least 5 ordered tasks: course/%s" % rel)
    else:
        tasks_ok += 1
        every = True
        for i, s in enumerate(steps):
            end = steps[i + 1].start() if i + 1 < len(steps) else len(turn)
            if not re.search(r"\*\*Check:\*\*\s+\S", turn[s.end():end]):
                every = False
                break
        if every:
            checks_ok += 1
        else:
            fail("every feature task needs a non-empty **Check:**: course/%s" % rel)

    work_body = body[work_pos:fail_pos]
    fail_body = body[fail_pos:]
    if len(re.findall(r"(?m)^- \[ \]", work_body)) >= 4:
        boxes_ok += 1
    else:
        fail("feature Check your work needs at least 4 boxes: course/%s" % rel)
    if len(re.findall(r"(?m)^- \*\*[^*]+:\*\*", fail_body)) >= 4:
        fails_ok += 1
    else:
        fail("feature If it fails needs at least 4 bullets: course/%s" % rel)
    key = re.sub(r"\s+", " ", (work_body + fail_body).strip())
    if key in seen_help:
        fail("feature help section repeats lesson %d: course/%s" % (seen_help[key], rel))
    else:
        seen_help[key] = n
        unique_ok += 1

    typ = block_after(body, "## Type this")
    see = block_after(body, "## See this")
    if not typ or typ[0] != "go":
        fail("feature Type this must be a Go block: course/%s" % rel)
        continue
    if not see or see[0] != "text":
        fail("feature See this must be a text block: course/%s" % rel)
        continue

    run_text = body[pos[1]:pos[2]]
    run_blocks = re.findall(r"```(bash|sh)\n(.*?)```", run_text, re.S)
    if not run_blocks:
        fail("feature Run this has no bash block: course/%s" % rel)
        continue
    run_ok = True
    for _, code in run_blocks:
        r = subprocess.run(["bash", "-n"], input=code, text=True, capture_output=True)
        if r.returncode != 0:
            run_ok = False
            fail("feature Run this has invalid bash: course/%s" % rel)
    if not run_ok:
        continue

    refs = re.findall(r"`((?:internal|cmd)/[^`\s]+\.go)`", body)
    if not refs:
        fail("feature lesson names no app file: course/%s" % rel)
    for ref in refs:
        clean = ref.rstrip(".,);:")
        app_refs += 1
        if os.path.exists(os.path.join(COURSE, "app", clean)):
            app_refs_ok += 1
        else:
            fail("feature lesson names a missing app file %s: course/%s" % (clean, rel))

    outdir = os.path.join(work, "l%03d" % n)
    os.makedirs(outdir)
    open(os.path.join(outdir, "main.go"), "w", encoding="utf-8").write(typ[1])
    env = dict(os.environ)
    env["PATH"] = os.path.expanduser("~/toolchain/go/bin") + os.pathsep + env.get("PATH", "")
    fmt = subprocess.run(["gofmt", "-l", "main.go"], cwd=outdir, env=env, capture_output=True, text=True)
    if fmt.returncode != 0 or fmt.stdout.strip():
        fail("feature lab is not gofmt-clean: course/%s" % rel)
        continue
    b = subprocess.run(["go", "build", "main.go"], cwd=outdir, env=env, capture_output=True, text=True, timeout=120)
    if b.returncode != 0:
        fail("feature lab build failed: course/%s: %s" % (rel, b.stderr[:300]))
        continue
    r = subprocess.run(["go", "run", "main.go"], cwd=outdir, env=env, capture_output=True, text=True, timeout=60)
    if r.returncode != 0:
        fail("feature lab run failed: course/%s: %s" % (rel, r.stderr[:300]))
        continue
    if norm(r.stdout) != norm(see[1]):
        fail("feature output mismatch: course/%s\nwant:\n%s\ngot:\n%s" % (rel, norm(see[1])[:300], norm(r.stdout)[:300]))
        continue
    labs_ok += 1

counts["feature lessons"] = len(ITEMS)
counts["six sections"] = "%d/%d" % (shape_ok, len(ITEMS))
counts["five ordered tasks"] = "%d/%d" % (tasks_ok, len(ITEMS))
counts["task checks"] = "%d/%d" % (checks_ok, len(ITEMS))
counts["Check your work"] = "%d/%d" % (boxes_ok, len(ITEMS))
counts["If it fails"] = "%d/%d" % (fails_ok, len(ITEMS))
counts["unique help sections"] = "%d/%d" % (unique_ok, len(ITEMS))
counts["typed Go labs"] = "%d/%d built and matched" % (labs_ok, len(ITEMS))
counts["max lines"] = "%d (%s)" % (max_lines[0], max_lines[1])
counts["app file refs"] = "%d/%d exist" % (app_refs_ok, app_refs)

def table_rows(path):
    rows = {}
    if not os.path.exists(path):
        return rows
    for line in read(path).splitlines():
        m = re.match(r"^\|\s*(\d+)\s*\|", line)
        if m:
            cells = [c.strip() for c in line.strip().strip("|").split("|")]
            if len(cells) >= 3:
                rows[int(m.group(1))] = cells
    return rows

book = table_rows(os.path.join(COURSE, "book-9-better", "README.md"))
cur = table_rows(os.path.join(COURSE, "CURRICULUM.md"))
chk = read(os.path.join(COURSE, "progress", "checklist.md"))
book_ok = cur_ok = chk_ok = 0
for item in ITEMS:
    n, time = item["n"], item["time"]
    if n in book and book[n][-1] == time:
        book_ok += 1
    else:
        fail("Book 9 README row/time missing for %d" % n)
    if n in cur and cur[n][-1] == time:
        cur_ok += 1
    else:
        fail("course map row/time missing for %d" % n)
    count = len(re.findall(r"Lesson\s+%d\b" % n, chk))
    if count == 1:
        chk_ok += 1
    else:
        fail("checklist has %d entries for feature lesson %d" % (count, n))
counts["book README rows"] = "%d/%d" % (book_ok, len(ITEMS))
counts["course map rows"] = "%d/%d" % (cur_ok, len(ITEMS))
counts["checklist rows"] = "%d/%d" % (chk_ok, len(ITEMS))

print("Improvement check")
for k, v in counts.items():
    print("  %-28s %s" % (k, v))
if fails:
    print("\nFAIL (%d)" % len(fails))
    for f in fails:
        print(" - " + f)
    sys.exit(1)
print("\nPASS: 25 optional feature lessons, one shape, all labs run.")
