#!/usr/bin/env python3
"""Prove the three ported prose rules are live, not vacuous.

Each rule is given a text that breaks it and a text that does not. The same
functions are called by check_voice.py, so a pass here is a pass in the gate.
The last two checks run the gate itself: every real lesson passes, and a
crafted lesson-shaped text is rejected with a non-zero exit code.

    python3 course/tools/test_voice_rules.py
"""
import os
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, HERE)
import voice_rules  # noqa: E402

CASES = [
    ("PROSE008 suspended compound",
     lambda t: voice_rules.suspended_compounds(t),
     "This file has subgroup- and topic-specific rules.",
     "This file has topic-specific rules for each subgroup."),
    ("PROSE010 dense hyphenation",
     lambda t: voice_rules.dense_hyphenation(t),
     "Use the read-only, write-only, end-to-end, copy-on-write path.",
     "Use the read-only path, and nothing else."),
    ("PROSE011 registered open compound",
     lambda t: voice_rules.open_compounds(t, ["use case"]),
     "Draw a use-case diagram first.",
     "Draw a use case diagram first."),
]


def main():
    fails = 0
    for name, rule, dirty, clean in CASES:
        bad = rule(dirty)
        good = rule(clean)
        if bad:
            print("ok   %s rejects %r" % (name, bad[0]))
        else:
            print("FAIL %s accepted a violation: %r" % (name, dirty))
            fails += 1
        if good:
            print("FAIL %s rejected clean prose: %r" % (name, good))
            fails += 1
        else:
            print("ok   %s accepts clean prose" % name)

    # The gate must accept every real lesson.
    r = subprocess.run([sys.executable, os.path.join(HERE, "check_voice.py")],
                       capture_output=True, text=True)
    if r.returncode == 0 and "PASS:" in r.stdout:
        print("ok   check_voice.py accepts all 105 lessons")
    else:
        print("FAIL check_voice.py rejected the course:\n" + r.stdout[-800:])
        fails += 1

    # The gate must reject a crafted covering text through the same entry point.
    with tempfile.NamedTemporaryFile("w", suffix=".md", delete=False) as f:
        f.write("This file has subgroup- and topic-specific rules, and a use-case "
                "path that is read-only, write-only, end-to-end, copy-on-write.\n")
        path = f.name
    try:
        r = subprocess.run([sys.executable, os.path.join(HERE, "check_voice.py"),
                            "--text", path], capture_output=True, text=True)
        fired = [w for w in ("suspended compound", "dense hyphenation",
                             "registered open compound") if w in r.stdout]
        if r.returncode != 0 and len(fired) == 3:
            print("ok   check_voice.py --text rejects all three violations")
        else:
            print("FAIL check_voice.py --text accepted a crafted violation")
            fails += 1
    finally:
        os.unlink(path)

    if fails:
        print("\nFAIL (%d)" % fails)
        return 1
    print("\nPASS: 3 rules reject a violation, accept clean prose, and run in the gate.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
