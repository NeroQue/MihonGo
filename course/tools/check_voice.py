#!/usr/bin/env python3
"""Check how a lesson teaches: depth, voice and when each idea arrives.

check_lessons.py and check_improvements.py prove that a lesson runs. This
check proves that a beginner can learn from it.

Four rule groups:

1. Depth. The idea is explained before the code (lead-in words), the program
   is taken apart in named steps, every step carries a reason and the failure
   it prevents, and the reader gets at least four tasks with a check each.
2. Voice. The stock-prose rules come from the writing skill's
   `scripts/audit_prose_patterns.py`: repeated sentences and openings, stock
   phrases, consecutive demonstrative openings, dash punctuation, short
   transition-led sentences, and formulaic connectives. DOMAIN_WORD_OVERUSE
   is reported, not failed, because "reader", "chapter" and "store" repeat on
   purpose in this course.
3. Progression. A type or method that the lab declares must be named in the
   lead-in before the reader meets it, and the lead-in must say what breaks
   without it. This is the "why now" rule: no abstraction without a reason.
4. Shape. Nine sections, a matching title, no code in Your turn.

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
PROFILE_PATH = os.path.join(ROOT, "course", "tools", "style-profile.json")
PROFILE = json.load(open(PROFILE_PATH, encoding="utf-8")) if os.path.exists(PROFILE_PATH) else {}
OPEN_COMPOUNDS = [str(x) for x in PROFILE.get("preferred_open_compounds", [])]
CORE = json.load(open(os.path.join(COURSE, "lessons.json"), encoding="utf-8"))
EXTRA = json.load(open(os.path.join(COURSE, "improvements.json"), encoding="utf-8"))

SECTIONS = ["## What you build", "## Type this", "## Run this", "## See this",
            "## How it works", "## Your turn", "## Check your work",
            "## If it fails", "## Next"]

# Depth floors. A lesson that meets these has room to teach, not only announce.
LEAD_WORDS = 120       # prose before the program
HOW_WORDS = 340        # prose inside How it works
STEP_WORDS = 60        # prose inside one named step
STEP_COUNT = 3         # named steps
TASKS = 4              # numbered tasks in Your turn

# The writing skill's stock phrases, plus the filler this course banned.
STOCK = [
    "it is important to note that", "it is worth noting that",
    "it should be noted that", "in today's rapidly evolving",
    "plays a crucial role", "plays a key role",
    "this underscores the importance of", "in the realm of",
    "a myriad of", "delve into", "dive into", "deep dive",
    "in this lesson", "in this step", "in this section",
    "by the end of this", "let's", "let us", "we will", "we'll",
    "we have", "we are", "our", "us", "seamless", "robust",
    "leverage", "utilize", "unlock", "powerful", "essential",
    "comprehensive", "note that", "keep in mind", "it's worth",
    "it is worth", "simply", "basically", "obviously", "clearly",
    "of course", "actually", "great job", "congratulations",
    "you've got this", "well done", "now that you",
    "at the end of the day", "the key takeaway", "in conclusion",
    "furthermore", "moreover", "additionally", "embark", "journey",
    "game-changer", "cutting-edge", "best practice", "this is where",
    "when it comes to", "a testament to", "it is important to",
    "it's important to", "make sure that", "plenty of", "a lot of",
    "lots of", "very", "really", "quite",
]
TRANSITION_OPENERS = {"additionally", "furthermore", "however",
                      "moreover", "overall", "therefore"}
DEICTIC = {"this", "these", "those", "such"}
STOPWORDS = {
    "a", "an", "and", "are", "as", "at", "be", "been", "being", "but", "by",
    "for", "from", "had", "has", "have", "in", "into", "is", "it", "its", "of",
    "on", "or", "that", "the", "their", "these", "this", "those", "to", "was",
    "were", "which", "while", "with", "within", "you", "your",
}
# Words that show the prose is naming a cost, not only describing a feature.
MOTIVE = ["because", "so that", "so the", "so you", "so a", "needed",
          "breaks", "break", "without", "cannot", "can't", "fails", "fails to",
          "loses", "dies", "wrong", "instead of", "stops", "panic",
          "no longer", "the problem", "is missing", "costs", "silent",
          "skipped", "empty", "never runs", "no tests"]

# First lesson where each Go feature is taught. The lab may not use it earlier.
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
seen_sentence = {}
checked = 0
words_total = 0
overuse = []


def fail(msg):
    fails.append(msg)


def read(path):
    return open(path, encoding="utf-8").read()


def split_code(body):
    code = "\n".join(m.group(1) for m in
                     re.finditer(r"```\w*[^\n]*\n(.*?)```", body, re.S))
    prose = re.sub(r"```\w*[^\n]*\n.*?```", "\n\n", body, flags=re.S)
    return prose, code


def prose_for_scan(prose):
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


def tokens(text):
    return [t.casefold().replace("’", "'")
            for t in re.findall(r"[A-Za-z]+(?:['-][A-Za-z]+)*", text)]


def norm_sentence(s):
    return " ".join(tokens(s))


def scan_voice(n, rel, prose):
    """The writing skill's observable patterns, at lesson scale."""
    scan = prose_for_scan(prose)
    low = scan.lower()

    hits = [p for p in STOCK
            if re.search(r"(?<![\w])" + re.escape(p) + r"(?![\w])", low)]
    if hits:
        fail("stock phrase %s: course/%s" % (", ".join(repr(h) for h in hits), rel))

    if "—" in re.sub(r"\[[^\]]*\]\([^)]*\)", "", prose):
        fail("dash punctuation in prose: course/%s" % rel)
    if re.search(r"(?im)^\s*Beyond\s+[^,]{1,80},", scan) or \
            re.search(r"(?i)\bdraw(?:s|ing|n)?\s+on\s+(?:data|evidence|insights|work|research|literature|experience|studies)\b", scan):
        fail("formulaic connective or indirect verb: course/%s" % rel)

    sents = sentences(scan)
    for s in sents:
        if word_count(s) > 45:
            fail("sentence over 45 words (%r): course/%s" % (s[:70], rel))
            break
    for para in re.split(r"\n\s*\n", scan):
        if len(sentences(para)) > 7:
            fail("paragraph over 7 sentences: course/%s" % rel)
            break

    toks = [tokens(s) for s in sents if tokens(s)]
    # PROSE006: two or more demonstrative openings in a row.
    run = 0
    for t in toks:
        if t[0] in DEICTIC:
            run += 1
            if run >= 2:
                fail("consecutive demonstrative openings: course/%s" % rel)
                break
        else:
            run = 0
    # PROSE002: the same four-word opening three or more times.
    openings = {}
    for t in toks:
        if len(t) >= 4:
            openings[" ".join(t[:4])] = openings.get(" ".join(t[:4]), 0) + 1
    repet = [k for k, v in openings.items() if v >= 3]
    if repet:
        fail("repeated sentence opening %r x%d: course/%s" %
             (repet[0], openings[repet[0]], rel))
    # PROSE008: suspended compounds such as "subgroup- and topic-specific".
    for m in re.finditer(r"\b[A-Za-z]+-\s+(?:and|or)\s+[A-Za-z]+(?:-[A-Za-z]+)+", scan):
        fail("suspended compound %r: course/%s" % (m.group(0), rel))
        break
    # PROSE010: four or more hyphenated compounds in one sentence.
    for s in sents:
        compounds = re.findall(r"\b[A-Za-z]+(?:-[A-Za-z]+)+\b", s)
        if len(compounds) >= 4:
            fail("dense hyphenation %s: course/%s" % (", ".join(compounds), rel))
            break
    # PROSE011: a registered open compound written with a hyphen.
    for compound in OPEN_COMPOUNDS:
        hyphenated = re.sub(r"\s+", "-", compound.strip())
        if re.search(r"(?<![A-Za-z])" + re.escape(hyphenated) + r"(?![A-Za-z])", scan, re.I):
            fail("registered open compound written hyphenated (%r): course/%s" %
                 (hyphenated, rel))
            break
    # PROSE009: a short sentence that only carries a transition.
    for s in sents:
        t = tokens(s)
        if t and len(t) <= 7 and t[0] in TRANSITION_OPENERS:
            fail("transition-only sentence %r: course/%s" % (s[:50], rel))
            break
    # PROSE001: the same sentence in two lessons.
    for s in sents:
        key = norm_sentence(s)
        if word_count(key) < 12:
            continue
        if key in seen_sentence and seen_sentence[key] != n:
            fail("sentence copied from lesson %d (%r): course/%s" %
                 (seen_sentence[key], s[:60], rel))
            break
        seen_sentence[key] = n
    # PROSE004: one five-word phrase in three or more sentences.
    grams = {}
    for s in sents:
        t = tokens(s)
        for i in range(0, len(t) - 4):
            gram = t[i:i + 5]
            if sum(w not in STOPWORDS for w in gram) < 2:
                continue
            grams.setdefault(" ".join(gram), set()).add(s)
    for gram, where in grams.items():
        if len(where) >= 3:
            fail("repeated five-word phrase %r x%d: course/%s" %
                 (gram, len(where), rel))
            break
    # PROSE005: one content word above 2% of the lesson. Reported only.
    toks_flat = [w for s in toks for w in s]
    eligible = [w for w in toks_flat
                if len(w) >= 4 and w not in STOPWORDS and w not in ("code", "link")]
    limit = max(8, int(len(toks_flat) * 0.02))
    for word, count in sorted({w: eligible.count(w) for w in set(eligible)}.items(),
                              key=lambda kv: -kv[1])[:1]:
        if count >= limit * 3:
            overuse.append("lesson %d: %s x%d" % (n, word, count))


items = []
for n, book, title, rel, time, builds, milestone in CORE:
    items.append((n, rel, title, TASKS))
for item in EXTRA:
    items.append((item["n"], item["file"], item["title"], max(TASKS, 5)))

want = set(int(a) for a in sys.argv[1:] if a.isdigit())
if want:
    items = [x for x in items if x[0] in want]

shape_ok = voice_ok = growth_ok = step_ok = lead_ok = depth_ok = why_ok = 0
for n, rel, want_title, min_tasks in sorted(items):
    path = os.path.join(COURSE, rel)
    if not os.path.exists(path):
        fail("missing lesson: course/%s" % rel)
        continue
    checked += 1
    body = read(path)
    prose, code = split_code(body)
    words_total += word_count(prose) + word_count(code)

    # ---- shape ----
    title = re.search(r"(?m)^# (\d+)\. (.+)$", body)
    if not title or int(title.group(1)) != n or title.group(2).strip() != want_title:
        fail("title does not match the manifest (%r): course/%s" % (want_title, rel))
    pos = [body.find(h) for h in SECTIONS]
    if not (all(p >= 0 for p in pos) and pos == sorted(pos)):
        fail("missing or reordered section: course/%s" % rel)
    elif body.count("## What you build") != 1 or body.count("## How it works") != 1:
        fail("a section heading appears twice: course/%s" % rel)
    else:
        shape_ok += 1

    turn = body[body.find("## Your turn"):body.find("## Check your work")]
    if "```" in turn:
        fail("Your turn contains a code block: course/%s" % rel)
    steps = list(re.finditer(r"(?m)^(\d+)\.\s", turn))
    if len(steps) < min_tasks or [int(s.group(1)) for s in steps] != list(range(1, len(steps) + 1)):
        fail("Your turn needs %d+ ordered tasks, has %d: course/%s" %
             (min_tasks, len(steps), rel))
    for i, s in enumerate(steps):
        end = steps[i + 1].start() if i + 1 < len(steps) else len(turn)
        if not re.search(r"\*\*Check:\*\*\s+\S", turn[s.end():end]):
            fail("task %d has no **Check:**: course/%s" % (i + 1, rel))
            break

    # ---- depth ----
    lead = re.search(r"(?ms)^## Type this\n(.*?)^```", body)
    lead_text = lead.group(1) if lead else ""
    lead_words = word_count(prose_for_scan(lead_text))
    if lead_words < LEAD_WORDS:
        fail("lead-in is %d words, want %d: course/%s" % (lead_words, LEAD_WORDS, rel))
    else:
        lead_ok += 1
    low_lead = prose_for_scan(lead_text).lower()
    if not any(cue in low_lead for cue in MOTIVE):
        fail("lead-in never says what breaks without this idea: course/%s" % rel)

    how = re.search(r"(?ms)^## How it works\n(.*?)^## ", body)
    if not how:
        fail("no How it works body: course/%s" % rel)
        continue
    how_body = how.group(1)
    how_words = word_count(prose_for_scan(how_body))
    parts = re.findall(r"(?ms)^### (.*?)(?=^### |\Z)", how_body)
    step_words = [word_count(prose_for_scan(p)) for p in parts]
    if how_words < HOW_WORDS:
        fail("How it works is %d words, want %d: course/%s" %
             (how_words, HOW_WORDS, rel))
    elif len(parts) < STEP_COUNT:
        fail("How it works has %d steps, want %d: course/%s" %
             (len(parts), STEP_COUNT, rel))
    elif min(step_words) < STEP_WORDS:
        fail("a step is %d words, want %d: course/%s" %
             (min(step_words), STEP_WORDS, rel))
    else:
        depth_ok += 1
    if len(parts) >= STEP_COUNT:
        step_ok += 1
    for i, part in enumerate(parts):
        text = part.lower()
        if not any(cue in text for cue in MOTIVE):
            fail("step %d never says what goes wrong: course/%s" % (i + 1, rel))
            break
        if "`" not in part:
            fail("step %d names no code: course/%s" % (i + 1, rel))
            break

    # ---- voice ----
    scan_voice(n, rel, prose)

    # ---- progression ----
    # An abstraction nobody uses is scaffolding, not a lesson.
    for name in re.findall(r"(?m)^type\s+(\w+)\s", code):
        if len(re.findall(r"\b%s\b" % name, code)) < 2:
            fail("type %s is declared and never used: course/%s" % (name, rel))
    declared = re.findall(r"(?m)^type\s+(\w+)\s", code)
    methods = re.findall(r"(?m)^func\s+\([^)]*?\*?(\w+)\)\s+(\w+)", code)
    named = [d for d in declared if d not in lead_text] + \
            [m[1] for m in methods if m[1] not in lead_text and m[1] not in lead_text.split()]
    if named:
        fail("lab declares %s, never named in the lead-in: course/%s" %
             (", ".join(sorted(set(named))[:4]), rel))
    else:
        why_ok += 1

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
counts["lead-in %dw" % LEAD_WORDS] = "%d/%d" % (lead_ok, checked)
counts["depth (how %dw, steps %dw)" % (HOW_WORDS, STEP_WORDS)] = "%d/%d" % (depth_ok, checked)
counts["named steps"] = "%d/%d" % (step_ok, checked)
counts["why now"] = "%d/%d" % (why_ok, checked)
counts["code growth"] = "%d/%d" % (growth_ok, checked)
counts["voice"] = "%d/%d" % (checked - sum(1 for f in fails if "course/" in f and
                                           any(w in f for w in ("stock", "dash", "repeated",
                                                                "transition", "copied",
                                                                "demonstrative", "55 words",
                                                                "45 words", "7 sentences"))), checked)
counts["average words"] = int(words_total / checked) if checked else 0
if overuse:
    counts["word overuse (report)"] = ", ".join(overuse)

print("Voice check")
for k, v in counts.items():
    print("  %-34s %s" % (k, v))
if fails:
    print("\nFAIL (%d)" % len(fails))
    for f in fails[:120]:
        print(" - " + f)
    if len(fails) > 120:
        print(" ... %d more" % (len(fails) - 120))
    sys.exit(1)
print("\nPASS: %d lessons teach, explain and stay in order." % checked)
