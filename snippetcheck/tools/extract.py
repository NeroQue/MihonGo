#!/usr/bin/env python3
"""Extract Go fences from the course, classify them, and emit a manifest."""
import os, re, glob, json, subprocess, sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
COURSE = os.path.join(ROOT, 'course')
OUT = os.path.join(ROOT, 'snippetcheck', 'blocks')
os.makedirs(OUT, exist_ok=True)

FYNE = ('fyne.', 'widget.', 'canvas.', 'container.', 'dialog.', 'theme.', 'test.NewApp', 'test.NewWindow', 'test.Tap', 'desktop.')
DECL = ('type ', 'func ', 'var ', 'const ', 'import ', 'package ', '//go:build')

def blocks():
    for path in sorted(glob.glob(os.path.join(COURSE, '**', '*.md'), recursive=True)):
        rel = os.path.relpath(path, ROOT)
        lines = open(path, encoding='utf-8').read().splitlines()
        i = 0
        section = ''
        while i < len(lines):
            if lines[i].startswith('## '):
                section = lines[i][3:].strip()
            if lines[i].startswith('```go'):
                start = i + 2
                i += 1
                body = []
                while i < len(lines) and not lines[i].startswith('```'):
                    body.append(lines[i]); i += 1
                text = '\n'.join(body).strip('\n')
                yield rel, start, text, section
            i += 1

def first_code(text):
    for line in text.splitlines():
        s = line.strip()
        if not s or s.startswith('//'):
            continue
        return s
    return ''

def gofmt_ok(src):
    p = subprocess.run(['gofmt'], input=src.encode(), capture_output=True)
    return p.returncode == 0, p.stderr.decode()

def classify(text, section=''):
    # A lesson explains its program in `## How it works` with small pieces of
    # the program: a signature, one method, an interface. Those are teaching
    # fragments, not files. They are counted and skipped, never scaffolded.
    if section.startswith('How it works'):
        whole = text.lstrip().startswith('package ') and 'func main(' in text
        if not whole:
            return 'fragment'

    if any(k in text for k in FYNE):
        return 'fyne'
    stripped = re.sub(r'^package \w+$', '', text, count=1, flags=re.M).strip()
    # A variadic call or parameter contains "..." but is still a valid file.
    ok, _ = gofmt_ok('package p\n' + stripped + '\n')
    if ok:
        return 'file'
    if '...' in text or '…' in text:
        return 'sketch'
    ok, _ = gofmt_ok('package p\nfunc snippet() {\n' + text + '\n}\n')
    if ok:
        return 'body'
    return 'unparsed'

manifest = []
for n, (rel, line, text, section) in enumerate(blocks()):
    kind = classify(text, section)
    first = first_code(text)
    entry = {'id': n, 'file': rel, 'line': line, 'kind': kind, 'first': first, 'lines': len(text.splitlines())}
    manifest.append(entry)
    d = os.path.join(OUT, f'b{n:03}')
    os.makedirs(d, exist_ok=True)
    open(os.path.join(d, 'snippet.go.txt'), 'w', encoding='utf-8').write(text)

json.dump(manifest, open(os.path.join(ROOT, 'snippetcheck', 'manifest.json'), 'w'), indent=1)
from collections import Counter
print('total', len(manifest), Counter(m['kind'] for m in manifest))
for m in manifest:
    if m['kind'] in ('file', 'body'):
        print(f"{m['id']:3} {m['kind']:5} {m['file']:34}:{m['line']:<4} {m['first'][:64]}")
