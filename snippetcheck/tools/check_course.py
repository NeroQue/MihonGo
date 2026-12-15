#!/usr/bin/env python3
"""Mechanical checks for the course: links, F-IDs, template sections, single definitions."""
import os, re, subprocess, sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
COURSE = os.path.join(ROOT, "course")
fails = []

def rel(p):
    return os.path.relpath(p, ROOT)

# 1. README links all 15 modules and each target exists. The legacy deep
# dives are off the main path, so --skip-scaffold checks only the milestones.
readme = os.path.join(COURSE, "README.md")
text = open(readme, encoding="utf-8").read()
mods = re.findall(r"\]\((\d{2}-[^)#]+\.md)\)", text)
seen = []
if "--skip-scaffold" not in sys.argv:
    for m in mods:
        if m not in seen:
            seen.append(m)
    for n in range(15):
        prefix = "%02d-" % n
        matches = [m for m in seen if m.startswith(prefix)]
        if not matches:
            fails.append("README missing link for module %02d" % n)
        elif not os.path.exists(os.path.join(COURSE, matches[0])):
            fails.append("README link target missing: %s" % matches[0])
    if len(seen) != 15:
        fails.append("README links %d distinct modules, want 15" % len(seen))

milestones = [int(x) for x in re.findall(r"\|\s*\*\*M\d[^|]*\*\*\s*\|\s*(\d{2})\s*\|", text)]
if len(milestones) < 8:
    fails.append("README milestone table has %d rows, want at least 8" % len(milestones))
if milestones != sorted(milestones):
    fails.append("README milestones out of module order: %s" % milestones)

def slug(h):
    h = h.strip().lower()
    h = re.sub(r"[^\w\s-]", "", h)
    return re.sub(r"\s+", "-", h)

# 2. Every local Markdown link and anchor resolves.
link_re = re.compile(r"\]\(([^)\s]+)\)")
md_files = []
for dirpath, _, files in os.walk(COURSE):
    for f in files:
        if f.endswith(".md"):
            md_files.append(os.path.join(dirpath, f))
for path in md_files:
    src = open(path, encoding="utf-8").read()
    for target in link_re.findall(src):
        if target.startswith(("http://", "https://", "mailto:", "#")):
            continue
        clean = target.split("#", 1)[0]
        if not clean:
            continue
        dest = os.path.normpath(os.path.join(os.path.dirname(path), clean))
        if not os.path.exists(dest):
            fails.append("%s: broken link %s" % (rel(path), target))
            continue
        if "#" in target and dest.endswith(".md"):
            anchor = target.split("#", 1)[1]
            headings = re.findall(r"(?m)^#{1,6}\s+(.*)$", open(dest, encoding="utf-8").read())
            if anchor not in {slug(h) for h in headings}:
                fails.append("%s: missing anchor %s in %s" % (rel(path), anchor, rel(dest)))

# 3. Template sections in every module.
for n in range(15):
    candidates = [f for f in os.listdir(COURSE) if f.startswith("%02d-" % n)]
    if not candidates:
        fails.append("module %02d missing" % n)
        continue
    body = open(os.path.join(COURSE, candidates[0]), encoding="utf-8").read()
    for heading in ("**Goal:**", "**Time:**", "**Builds:**", "## Checkpoint", "## Pitfalls"):
        if heading not in body:
            fails.append("%s: missing %s" % (candidates[0], heading))
    cp, pf = body.find("## Checkpoint"), body.find("## Pitfalls")
    if cp >= 0 and pf >= 0 and cp > pf:
        fails.append("%s: ## Pitfalls comes before ## Checkpoint" % candidates[0])

# 4. Every F-ID has exactly one definition and every reference exists.
findings = open(os.path.join(COURSE, "reference", "findings.md"), encoding="utf-8").read()
defined = set(re.findall(r"\*\*(F-\d{2}) \[", findings))
referenced = set()
for path in md_files:
    src = open(path, encoding="utf-8").read()
    if os.path.basename(path) != "findings.md":
        referenced |= set(re.findall(r"\bF-\d{2}\b", src))
for f in sorted(referenced - defined):
    fails.append("F-ID referenced but not defined: %s" % f)
for f in sorted(defined - referenced):
    fails.append("F-ID defined but never referenced: %s" % f)

# 4b. Code fences are balanced.
for path in md_files:
    if open(path, encoding="utf-8").read().count("```") % 2:
        fails.append("%s: unbalanced code fences" % rel(path))

# 5. Single definition of the shared types.
defs = {"Page": 0, "PageSource": 0}
for path in md_files:
    src = open(path, encoding="utf-8").read()
    defs["Page"] += len(re.findall(r"(?m)^type Page\[T any\] struct", src))
    defs["PageSource"] += len(re.findall(r"(?m)^type PageSource interface", src))
if defs["Page"] != 1:
    fails.append("Page[T] has %d definitions, want 1" % defs["Page"])
if defs["PageSource"] != 1:
    fails.append("PageSource has %d definitions, want 1" % defs["PageSource"])

if "--skip-scaffold" not in sys.argv:
    enum = os.path.join(os.path.dirname(os.path.abspath(__file__)), "enumerate.py")
    res = subprocess.run([sys.executable, enum], capture_output=True, text=True)
    summary = [l for l in res.stdout.splitlines() if l.startswith("support names:")]
    if res.returncode != 0:
        fails.append("scaffold enumeration failed:\n" + res.stdout.strip()[-4000:])
    print("scaffold enumeration: " + (summary[0] if summary else "no summary"))
else:
    print("scaffold enumeration: skipped (main-path labs are self-contained)")

if "--skip-scaffold" in sys.argv:
    print("modules linked: skipped (legacy deep dives)")
else:
    print("modules linked: %d" % len(seen))
print("markdown files checked: %d" % len(md_files))
print("F-IDs: %d defined, %d referenced" % (len(defined), len(referenced)))
print("shared type definitions: %s" % defs)
if fails:
    print("\nFAIL (%d)" % len(fails))
    for f in fails:
        print(" -", f)
    sys.exit(1)
print("\nOK: links, anchors, template order, milestones, F-IDs, shared types and scaffold names all consistent")
