#!/usr/bin/env python3
"""The three prose rules that came from the writing skill's audit.

They live here, not inside check_voice.py, so a test can call the exact code
the checker runs. Each function takes prose and returns a list of matches. An
empty list means the prose is clean for that rule.

PROSE008  suspended compound, such as "subgroup- and topic-specific"
PROSE010  four or more hyphenated compounds in one sentence
PROSE011  a registered open compound written with a hyphen
"""
import re

SUSPENDED = re.compile(r"\b[A-Za-z]+-\s+(?:and|or)\s+[A-Za-z]+(?:-[A-Za-z]+)+")
HYPHENATED = re.compile(r"\b[A-Za-z]+(?:-[A-Za-z]+)+\b")


def sentences(text):
    parts = re.split(r"(?<=[.!?])\s+", re.sub(r"\s+", " ", text).strip())
    return [p for p in parts if p.strip()]


def suspended_compounds(text):
    """PROSE008: return each suspended compound in the text."""
    return [m.group(0) for m in SUSPENDED.finditer(text)]


def dense_hyphenation(text, limit=4):
    """PROSE010: return the compounds of any sentence at or above the limit."""
    out = []
    for sentence in sentences(text):
        compounds = HYPHENATED.findall(sentence)
        if len(compounds) >= limit:
            out.append(", ".join(compounds))
    return out


def open_compounds(text, compounds):
    """PROSE011: return hyphens that a registered open compound should not have."""
    out = []
    for compound in compounds:
        hyphenated = re.sub(r"\s+", "-", str(compound).strip())
        if not hyphenated:
            continue
        if re.search(r"(?<![A-Za-z])" + re.escape(hyphenated) + r"(?![A-Za-z])",
                     text, re.I):
            out.append(hyphenated)
    return out
