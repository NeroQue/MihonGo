#!/usr/bin/env python3
"""Prove that every scaffold declaration is taught by the course.

A support name must match a course declaration of the same kind (type, func,
method with the same receiver, var, const). Otherwise it is either a documented
learner-written helper or a failure. Qualified scaffold exports are matched in a
course block with the same package clause.
"""
import glob, json, os, re, sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
COURSE = os.path.join(ROOT, "course")
GEN = os.path.join(ROOT, "snippetcheck", "gen")
PKGS = ("domain", "errs", "natural", "httpclient", "sources", "mangadex")

def symbols_in(src):
    out = []
    for m in re.finditer(r"(?m)^type\s+(\w+)", src):
        out.append((m.group(1), "type", ""))
    for m in re.finditer(r"(?m)^func\s*\(\s*\w*\s*\*?(\w+)\s*\)\s*(\w+)", src):
        out.append((m.group(2), "method", m.group(1)))
    for m in re.finditer(r"(?m)^func\s+(\w+)", src):
        out.append((m.group(1), "func", ""))
    for m in re.finditer(r"(?m)^var\s+(\w+)", src):
        out.append((m.group(1), "var", ""))
    for m in re.finditer(r"(?m)^const\s+(\w+)", src):
        out.append((m.group(1), "const", ""))
    for m in re.finditer(r"(?ms)^var\s*\((.*?)^\)", src):
        for line in m.group(1).splitlines():
            mm = re.match(r"\s*(\w+)", line)
            if mm and mm.group(1) != "_":
                out.append((mm.group(1), "var", ""))
    for m in re.finditer(r"(?ms)^const\s*\((.*?)^\)", src):
        for line in m.group(1).splitlines():
            mm = re.match(r"\s*(\w+)", line)
            if mm and mm.group(1) != "_":
                out.append((mm.group(1), "const", ""))
    return out

def course_defs():
    flat, exact, pkgdefs = {}, {}, {}
    for path in sorted(glob.glob(os.path.join(COURSE, "**", "*.md"), recursive=True)):
        text = open(path, encoding="utf-8").read()
        for m in re.finditer(r"```go\n(.*?)```", text, re.S):
            line = text[: m.start()].count("\n") + 1
            body = m.group(1)
            pm = re.search(r"(?m)^package\s+(\w+)", body)
            pkg = pm.group(1) if pm else ""
            loc = "%s:%d" % (os.path.relpath(path, ROOT), line)
            for name, kind, recv in symbols_in(body):
                flat.setdefault(name, []).append(loc)
                exact.setdefault((name, kind, recv), []).append(loc)
                if pkg:
                    pkgdefs.setdefault((pkg, name, kind, recv), []).append(loc)
    return flat, exact, pkgdefs

def scaffold_exports():
    out = {}
    for pkg in PKGS:
        syms = set()
        for path in glob.glob(os.path.join(ROOT, "snippetcheck", pkg, "*.go")):
            for name, kind, recv in symbols_in(open(path, encoding="utf-8").read()):
                if kind != "method":
                    syms.add((name, kind, recv))
        out[pkg] = syms
    return out

def support_uses():
    path = os.path.join(GEN, "support.json")
    if not os.path.exists(path):
        sys.exit("missing gen/support.json; run tools/gen.py first")
    records = json.load(open(path))
    uses, mismatches = {}, []
    for rec in records:
        declared = {tuple(x) for x in rec.get("symbols", [])}
        support_go = os.path.join(GEN, rec["pkg"], "support.go")
        actual = {s for s in symbols_in(open(support_go, encoding="utf-8").read()) if s[0] != "_"} if os.path.exists(support_go) else set()
        extra = actual - declared
        gone = declared - actual
        if extra or gone:
            mismatches.append("%s: support.json vs support.go extra=%s missing=%s" % (rec["pkg"], sorted(extra), sorted(gone)))
        for sym in declared:
            uses.setdefault(sym, set()).add(rec["pkg"])
    return uses, mismatches

def qualified_uses():
    uses = {}
    for path in glob.glob(os.path.join(GEN, "*", "snippet.go")):
        src = open(path, encoding="utf-8").read()
        src = re.sub(r"//[^\n]*", "", src)
        for pkg, name in re.findall(r"\b(domain|errs|natural|httpclient|sources|mangadex)\.(\w+)", src):
            uses.setdefault((pkg, name), set()).add(os.path.basename(os.path.dirname(path)))
    return uses

def helper_ok(name, helpers):
    h = helpers[name]
    src = open(os.path.join(ROOT, h["file"]), encoding="utf-8").read()
    return ("You write this" in src) and (name in src or name.split(".")[-1] in src)

def main():
    helpers_path = os.path.join(ROOT, "snippetcheck", "helpers.json")
    helpers = json.load(open(helpers_path)) if os.path.exists(helpers_path) else {}
    flat, exact, pkgdefs = course_defs()
    exports = scaffold_exports()
    sup, mismatches = support_uses()
    q = qualified_uses()

    rows, missing = [], []
    for sym in sorted(sup):
        name, kind, recv = sym
        supplied = len(sup[sym])
        label = name + ("." + recv if recv else "")
        if name in helpers:
            if not helper_ok(name, helpers):
                missing.append(name)
                rows.append((label, kind, "%d packages" % supplied, helpers[name]["file"], "UNDOCUMENTED"))
            else:
                rows.append((label, kind, "%d packages" % supplied, helpers[name]["file"], "learner"))
            continue
        where = exact.get(sym)
        if where:
            rows.append((label, kind, "%d packages" % supplied, ", ".join(where[:2]), "course"))
        else:
            missing.append(label)
            rows.append((label, kind, "%d packages" % supplied, "-", "MISSING"))

    qrows = []
    for (pkg, name), pkgs in sorted(q.items()):
        syms = [s for s in exports.get(pkg, set()) if s[0] == name]
        if not syms:
            continue
        if (pkg + "." + name) in helpers or name in helpers:
            key = pkg + "." + name if (pkg + "." + name) in helpers else name
            if helper_ok(key, helpers):
                qrows.append((pkg + "." + name, "export", "qualified", helpers[key]["file"], "learner"))
            else:
                missing.append(pkg + "." + name)
                qrows.append((pkg + "." + name, "export", "qualified", helpers[key]["file"], "UNDOCUMENTED"))
            continue
        where = []
        for sname, kind, recv in syms:
            where += pkgdefs.get((pkg, sname, kind, recv), [])
        if where:
            qrows.append((pkg + "." + name, "export", "qualified", ", ".join(where[:2]), "course"))
        else:
            missing.append(pkg + "." + name)
            qrows.append((pkg + "." + name, "export", "qualified", "-", "MISSING"))

    if "--json" in sys.argv:
        print(json.dumps({
            "support": [{"name": r[0], "kind": r[1], "packages": r[2], "where": r[3], "status": r[4]} for r in rows],
            "qualified": [{"name": r[0], "where": r[3], "status": r[4]} for r in qrows],
            "helpers": helpers,
            "missing": missing,
            "mismatches": mismatches,
        }, indent=1))
        return 1 if (missing or mismatches) else 0

    print("%-26s %-9s %-14s %-40s %s" % ("NAME", "KIND", "SUPPLIED", "COURSE / HELPER", "STATUS"))
    for r in rows + qrows:
        print("%-26s %-9s %-14s %-40s %s" % r)
    print()
    print("support names: %d; qualified scaffold exports used: %d; missing: %d; support.go mismatches: %d" %
          (len(sup), len(qrows), len(missing), len(mismatches)))
    for name in missing:
        print("MISSING:", name)
    for m in mismatches:
        print("MISMATCH:", m)
    return 1 if (missing or mismatches) else 0

if __name__ == "__main__":
    sys.exit(main())
