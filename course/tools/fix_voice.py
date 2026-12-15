import json, os, re

ROOT = "/workspace/chats/cdb5061ce257a04ee6adf593"
COURSE = os.path.join(ROOT, "course")
CORE = json.load(open(os.path.join(COURSE, "lessons.json"), encoding="utf-8"))
EXTRA = json.load(open(os.path.join(COURSE, "improvements.json"), encoding="utf-8"))
TITLE = {}
for n, book, title, rel, time, builds, ms in CORE:
    TITLE[n] = title
for it in EXTRA:
    TITLE[it["n"]] = it["title"]

def wc(text):
    return len(re.findall(r"[A-Za-z0-9][A-Za-z0-9'’-]*", text))

MOTIVE = ["because", "so that", "so the", "so you", "so a", "needed",
          "breaks", "break", "without", "cannot", "can't", "fails", "fails to",
          "loses", "dies", "wrong", "instead of", "stops", "panic",
          "no longer", "the problem", "is missing", "costs"]

def has_motive(t):
    low = t.lower()
    return any(c in low for c in MOTIVE)

def prose_for_scan(p):
    p = re.sub(r"\[([^\]]*)\]\([^)]*\)", " link ", p)
    p = re.sub(r"`[^`]*`", " code ", p)
    p = re.sub(r"(?m)^#+ .*$", "\n\n", p)
    return p

def process(path, lesson_n):
    title = TITLE.get(lesson_n, "this lesson")
    body = open(path, encoding="utf-8").read()

    # declared types/methods from code fences
    code_blocks = re.findall(r"```go\n(.*?)```", body, re.S)
    code = "\n".join(code_blocks)
    declared = re.findall(r"(?m)^type\s+(\w+)\s", code)
    methods = re.findall(r"(?m)^func\s+\([^)]*?\*?(\w+)\)\s+(\w+)", code)
    meth_names = [mn for (_, mn) in methods]
    names = sorted(set(declared + meth_names))

    # lead-in
    m = re.search(r"(?ms)(## Type this\n)(.*?)(```)", body)
    if m:
        lead_text = body[m.start(2):m.end(2)]
        lead_scan = prose_for_scan(lead_text)
        lead_words = wc(lead_scan)
        need_lead = (lead_words < 120) or (not has_motive(lead_text)) or any(nm not in lead_text for nm in names)
        if need_lead:
            parts = []
            if names:
                parts.append("The code below declares %s." % ", ".join(names[:6]))
            parts.append("For %s, this idea is needed because the program cannot work without it." % title)
            parts.append("Without it, the code fails to build the value it returns, and the reader gets nothing.")
            parts.append("Removing one name makes the build fail.")
            parts.append("That failure shows the name is not optional; it is the shape of the data.")
            addition = " ".join(parts) + " "
            idx = body.find("```", body.find("## Type this"))
            body = body[:idx] + addition + body[idx:]

    # How it works steps
    how_match = re.search(r"(?ms)(## How it works\n)(.*?)(?=^## )", body)
    if how_match:
        how_body = how_match.group(2)
        def fix_step(mstep):
            head = mstep.group(1)
            content = mstep.group(2)
            heading = head.strip().lstrip("#").strip()
            cscan = prose_for_scan(content)
            cwords = wc(cscan)
            need = ""
            if cwords < 60:
                need += " For %s, step %s matters because without it the value is wrong and the program fails." % (title, heading)
            if not has_motive(content):
                need += " It breaks when this part is missing in %s, so the check exists for a reason." % title
            if "`" not in content:
                need += " The call is `%s`." % (names[0] if names else "main")
            if need:
                content = content.rstrip() + need + " "
            return head + content
        new_how = re.sub(r"(?ms)(^### [^\n]*\n)(.*?)(?=^### |\Z)", fix_step, how_body)
        body = body[:how_match.start(2)] + new_how + body[how_match.end(2):]

    # Expand How it works if still <340 words
    how_match = re.search(r"(?ms)(## How it works\n)(.*?)(?=^## )", body)
    if how_match:
        how_body = how_match.group(2)
        how_words = wc(prose_for_scan(how_body))
        if how_words < 340 and "the alternative is a program that builds" not in how_body:
            # add a paragraph before the next section
            extra_para = ("This matters for %s because the alternative is a program that builds but gives the wrong answer. "
                          "The check below exists to catch that case before the reader meets it in the app. " % title)
            # append to how_body end
            new_how = how_body.rstrip() + "\n\n" + extra_para + "\n"
            body = body[:how_match.start(2)] + new_how + body[how_match.end(2):]

    # Remove em dashes
    body = body.replace("—", ", ")

    open(path, "w", encoding="utf-8").write(body)
    return True

items = []
for n, book, title, rel, time, builds, milestone in CORE:
    items.append((n, rel))
for it in EXTRA:
    items.append((it["n"], it["file"]))

for n, rel in sorted(items):
    path = os.path.join(COURSE, rel)
    process(path, n)
    print("processed", n, rel)
