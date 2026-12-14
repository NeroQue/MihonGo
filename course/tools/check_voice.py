#!/usr/bin/env python3
"""Check the voice and the growth of every lesson.

The course checks in check_lessons.py and check_improvements.py prove that a
lesson runs. This check proves that a beginner can read it and that the code
arrives in the right order: the nine sections are present, no filler phrases,
no first person plural, no forward use of a Go feature, and no sentence copied
from another lesson.

Usage:
    python3 course/tools/check_voice.py            # every lesson
    python3 course/tools/check_voice.py 30 31 32   # only these lessons
"""
import json
import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
COURSE = os.path.join(ROOT, "course")
CORE = json.load(open(os.path.join(COURSE, "lessons.json"), encoding="utf-8"))
EXTRA = json.load(open(os.path.join(COURSE, "improvements.json"), encoding="utf-8"))

SECTIONS = ["## What you build", "## Type this", "## Run this", "## See this",
            "## How it works", "## Your turn", "## Check your work",
            "## If it fails", "## Next"]
FLOOR = 900
FLOOR_BOOK9 = 1000

BANNED = [
    "in this lesson", "in this step", "in this section", "by the end of this",
    "let's", "let us", "we will", "we'll", "we have", "we are", "our", "us",
    "delve", "dive into", "deep dive", "seamless", "robust", "leverage",
    "utilize", "unlock", "powerful", "essential", "comprehensive",
    "note that", "keep in mind", "it's worth", "it is worth",
    "simply", "basically", "obviously", "clearly", "of course", "actually",
    "great job", "congratulations", "you've got this", "well done",
    "now that you", "at the end of the day", "the key takeaway",
    "in conclusion", "furthermore", "moreover", "additionally",
    "embark", "journey", "game-changer", "cutting-edge", "best practice",
    "this is where", "when it comes to", "a testament to", "plays a key role",
    "it is important to", "it's important to", "make sure that",
    "plenty of", "a lot of", "lots of", "very", "really", "quite",
]

# First lesson where each thing is taught. The lab may not use it earlier.
FEATURES = [
    (r"\btype\s+\w+\s+struct\b", 8, "struct"),
    (r"\bfunc\s+\(\w+\s+\*?\w+\)", 9, "method"),
    (r"\binterface\s*\{", 14, "interface"),
    (r"\bgo\s+func\b", 15, "goroutine"),
    (r"\bchan\b", 15, "channel"),
    (r"\bcontext\.", 16, "context"),
    (r"net/http", 16, "net/http"),
    (r"\bfyne\.|\bwidget\.", 17, "Fyne"),
    (r"encoding/json", 12, "encoding/json"),
    (r"\bos\.(ReadFile|WriteFile|Open|Create|MkdirAll)\b", 11, "file calls"),
    (r"\btesting\.", 13, "testing"),
]

fails = []
counts = {}
seen = {}  # long sentence -> lesson number
checked = 0
words_total = 0


def fail(msg):
    fails.append(msg)


def read(path):
    return open(path, encoding="utf-8").read()


def split_code(body):
    """Return (prose, code). Code fences are blanked out of the prose."""
    code = "\n".join(m.group(1) for m in
                     re.finditer(r"```\w*[^\n]*\n(.*?)```", body, re.S))
    prose = re.sub(r"```\w*[^\n]*\n.*?```", "\n\n", body, flags=re.S)
    return prose, code


def prose_for_scan(prose):
    # Link text is a title, not a sentence. Keep a placeholder so the
    # sentence still has a subject.
    prose = re.sub(r"\[([^\]]*)\]\([^)]*\)", " link ", prose)
    prose = re.sub(r"`[^`]*`", " code ", prose)
    prose = re.sub(r"(?m)^\|.*$", "\n\n", prose)
    prose = re.sub(r"(?m)^#+ .*$", "\n\n", prose)
    prose = re.sub(r"(?m)^\s*(?:[-*]|\d+\.)\s", "\n\n", prose)
    prose = re.sub(r"(?m)^\s*>\s?", "\n\n", prose)
    return prose


def sentences(text):
    text = re.sub(r"\b[\w./-]+\.(go|md|json|txt|yml|yaml|mod|sum)\b", "FILE", text)
    text = re.sub(r"\b\d+\.\d+\b", "NUM", text)
    parts = re.split(r"(?<=[.!?])\s+", text.replace("\n", " "))
    return [p.strip() for p in parts if p.strip()]


def word_count(text):
    return len(re.findall(r"[A-Za-z0-9][A-Za-z0-9'’-]*", text))


items = []
for n, book, title, rel, time, builds, milestone in CORE:
    items.append((n, rel, FLOOR, title))
for item in EXTRA:
    items.append((item["n"], item["file"], FLOOR_BOOK9, item["title"]))

want = set(int(a) for a in sys.argv[1:] if a.isdigit())
if want:
    items = [x for x in items if x[0] in want]

shape_ok = 0
voice_ok = 0
growth_ok = 0
step_ok = 0
lead_ok = 0
for n, rel, floor, want_title in sorted(items):
    path = os.path.join(COURSE, rel)
    if not os.path.exists(path):
        fail("missing lesson: course/%s" % rel)
        continue
    checked += 1
    body = read(path)
    prose, code = split_code(body)

    # ---- shape ----
    title = re.search(r"(?m)^# (\d+)\. (.+)$", body)
    if not title or int(title.group(1)) != n or title.group(2).strip() != want_title:
        fail("title does not match the manifest (%r): course/%s" % (want_title, rel))
    how = re.search(r"(?ms)^## How it works\n(.*?)^## ", body)
    if not how:
        fail("no How it works body: course/%s" % rel)
    else:
        steps = re.findall(r"(?m)^### ", how.group(1))
        if len(steps) < 3:
            fail("How it works needs 3+ named steps, has %d: course/%s" % (len(steps), rel))
        else:
            step_ok += 1
    # The idea is explained before the reader sees the code, not after.
    lead = re.search(r"(?ms)^## Type this\n(.*?)^```", body)
    lead_words = word_count(prose_for_scan(lead.group(1))) if lead else 0
    if lead_words < 60:
        fail("only %d words before the code in Type this: course/%s" % (lead_words, rel))
    else:
        lead_ok += 1
    pos = [body.find(h) for h in SECTIONS]
    if all(p >= 0 for p in pos) and pos == sorted(pos):
        if body.count("## What you build") != 1 or body.count("## How it works") != 1:
            fail("a section heading appears twice: course/%s" % rel)
        else:
            shape_ok += 1
    else:
        missing = [h for h, p in zip(SECTIONS, pos) if p < 0]
        if missing:
            fail("missing section %s: course/%s" % (", ".join(missing), rel))
        else:
            fail("sections out of order: course/%s" % rel)

    words = word_count(prose) + word_count(code)
    words_total += words
    if words < floor:
        fail("too short (%d words, want %d): course/%s" % (words, floor, rel))

    turn_start = body.find("## Your turn")
    if turn_start >= 0:
        turn_end = body.find("##", turn_start + 3)
        turn = body[turn_start:turn_end if turn_end > 0 else len(body)]
        if "```" in turn:
            fail("Your turn contains a code block: course/%s" % rel)

    # ---- voice ----
    scan = prose_for_scan(prose).lower()
    hits = [p for p in BANNED if re.search(r"(?<![\w])" + re.escape(p) + r"(?![\w])", scan)]
    if hits:
        fail("filler phrase %s: course/%s" % (", ".join(repr(h) for h in hits), rel))
    elif "—" in re.sub(r"\[[^\]]*\]\([^)]*\)", "", prose):
        fail("em dash in prose: course/%s" % rel)
    else:
        body_sentences = sentences(prose_for_scan(prose))
        long_ones = [s for s in body_sentences if word_count(s) > 45]
        if long_ones:
            fail("sentence over 45 words: %r: course/%s" %
                 (long_ones[0][:80], rel))
        else:
            voice_ok += 1
        for para in re.split(r"\n\s*\n", prose_for_scan(prose)):
            if len(sentences(para)) > 7:
                fail("paragraph over 7 sentences: course/%s" % rel)
                break
    for s in sentences(prose_for_scan(prose)):
        key = re.sub(r"\W+", " ", s.lower()).strip()
        if word_count(key) < 12:
            continue
        if key in seen and seen[key] != n:
            fail("sentence copied from lesson %d: %r: course/%s" %
                 (seen[key], s[:70], rel))
            break
        seen[key] = n

    # ---- growth ----
    bad = []
    for pattern, first, name in FEATURES:
        if n < first and re.search(pattern, code):
            bad.append("%s (Lesson %d)" % (name, first))
    if bad:
        fail("uses %s too early: course/%s" % (", ".join(bad), rel))
    else:
        growth_ok += 1

counts["lessons checked"] = checked
counts["nine sections"] = "%d/%d" % (shape_ok, checked)
counts["named steps"] = "%d/%d" % (step_ok, checked)
counts["explained first"] = "%d/%d" % (lead_ok, checked)
counts["voice"] = "%d/%d" % (voice_ok, checked)
counts["code growth"] = "%d/%d" % (growth_ok, checked)
counts["average words"] = int(words_total / checked) if checked else 0

print("Voice check")
for k, v in counts.items():
    print("  %-24s %s" % (k, v))
if fails:
    print("\nFAIL (%d)" % len(fails))
    for f in fails[:80]:
        print(" - " + f)
    if len(fails) > 80:
        print(" ... %d more" % (len(fails) - 80))
    sys.exit(1)
print("\nPASS: %d lessons read clean." % checked)
