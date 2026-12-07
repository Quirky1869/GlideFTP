#!/usr/bin/env python3
"""Publish the entries of issues-to-github.txt as GitHub issues.

For each entry (in file order) whose title does not exist yet on GitHub:
  1. create the issue (body = Description, labels = Labels),
  2. post the "Solution (closing comment)" as a comment,
  3. close it (completed, or "not planned" for the wont-fix label).

Safety:
  - an entry whose title already exists (open or closed issue) is skipped,
    so the workflow can be re-run at will;
  - the number GitHub will give (last issue/PR number + 1) must match the
    entry's "#N", otherwise the run stops (the texts reference each other
    by number, "see #119"). ALLOW_MISMATCH=true disables this check;
  - DRY_RUN=true only prints what would be done.

Env: GITHUB_TOKEN, GITHUB_REPOSITORY (owner/repo), ISSUES_FILE,
     DRY_RUN, ALLOW_MISMATCH, ONLY (e.g. "126-130" or "131", optional).
Standard library only.
"""

import json
import os
import re
import sys
import time
import urllib.error
import urllib.request

API = "https://api.github.com"
TOKEN = os.environ.get("GITHUB_TOKEN", "")
REPO = os.environ.get("GITHUB_REPOSITORY", "")
FILE = os.environ.get("ISSUES_FILE", "issues-to-github.txt")
DRY_RUN = os.environ.get("DRY_RUN", "true").lower() == "true"
ALLOW_MISMATCH = os.environ.get("ALLOW_MISMATCH", "false").lower() == "true"
ONLY = os.environ.get("ONLY", "").strip()

# File label -> GitHub label (case is ignored by GitHub anyway).
LABEL_ALIASES = {"wont-fix": "wontfix"}
NOT_PLANNED_LABELS = {"wontfix"}
PAUSE = 2  # seconds between write calls (GitHub secondary rate limit)


def api(method, path, data=None):
    req = urllib.request.Request(
        API + path,
        method=method,
        data=json.dumps(data).encode() if data is not None else None,
        headers={
            "Authorization": f"Bearer {TOKEN}",
            "Accept": "application/vnd.github+json",
            "X-GitHub-Api-Version": "2022-11-28",
            "User-Agent": "glideftp-issues-workflow",
        },
    )
    try:
        with urllib.request.urlopen(req) as resp:
            body = resp.read()
            return json.loads(body) if body else None
    except urllib.error.HTTPError as e:
        sys.exit(f"GitHub API {method} {path} -> {e.code}: {e.read().decode()[:500]}")


def parse(path):
    text = open(path, encoding="utf-8").read()
    entries = []
    # Split on the "#N" lines (not on "---", which can be forgotten).
    parts = re.split(r"^#(\d+)[ \t]*$", text, flags=re.M)
    for num, chunk in zip(parts[1::2], parts[2::2]):
        chunk = re.sub(r"\n---[ \t]*\s*$", "", chunk.rstrip())
        lines = chunk.strip("\n").split("\n")
        e = {"num": int(num), "title": "", "labels": [], "desc": [], "sol": []}
        section = None
        for line in lines:
            if section is None and line.startswith("Title:"):
                e["title"] = line[6:].strip()
            elif section is None and line.startswith("Labels:"):
                e["labels"] = [l.strip() for l in line[7:].split(",") if l.strip()]
            elif section is None and line.startswith("Version fixed:"):
                pass
            elif line.strip() == "Description:" and section is None:
                section = "desc"
            elif re.match(r"^Solution.*:\s*$", line) and section == "desc":
                section = "sol"
            elif section:
                e[section].append(line)
        e["desc"] = "\n".join(e["desc"]).strip()
        e["sol"] = "\n".join(e["sol"]).strip()
        e["labels"] = [LABEL_ALIASES.get(l.lower(), l) for l in e["labels"]]
        if not e["title"] or not e["desc"]:
            sys.exit(f"Entry #{e['num']}: missing Title or Description")
        entries.append(e)
    return entries


def in_only(num):
    if not ONLY:
        return True
    if "-" in ONLY:
        a, b = ONLY.split("-", 1)
        return int(a) <= num <= int(b)
    return num == int(ONLY)


def existing_issues():
    titles, page = set(), 1
    while True:
        items = api("GET", f"/repos/{REPO}/issues?state=all&per_page=100&page={page}")
        if not items:
            return titles
        for it in items:
            if "pull_request" not in it:
                titles.add(it["title"].strip())
        page += 1


def last_number():
    # Issues and pull requests share the same numbering.
    items = api("GET", f"/repos/{REPO}/issues?state=all&sort=created&direction=desc&per_page=1")
    return items[0]["number"] if items else 0


def ensure_labels(wanted):
    have, page = set(), 1
    while True:
        items = api("GET", f"/repos/{REPO}/labels?per_page=100&page={page}")
        if not items:
            break
        have |= {l["name"].lower() for l in items}
        page += 1
    for name in sorted({l for l in wanted if l.lower() not in have}, key=str.lower):
        print(f"  + label '{name}' (created)")
        if not DRY_RUN:
            api("POST", f"/repos/{REPO}/labels", {"name": name, "color": "ededed"})
            have.add(name.lower())


def main():
    if not TOKEN or not REPO:
        sys.exit("GITHUB_TOKEN and GITHUB_REPOSITORY are required")
    entries = [e for e in parse(FILE) if in_only(e["num"])]
    print(f"{len(entries)} entries read from {FILE}" + (f" (ONLY={ONLY})" if ONLY else ""))
    if DRY_RUN:
        print("DRY RUN: nothing will be written to GitHub\n")

    titles = existing_issues()
    todo = []
    for e in entries:
        if e["title"] in titles:
            print(f"#{e['num']}: already on GitHub, skipped")
        else:
            todo.append(e)
    if not todo:
        print("\nNothing to publish.")
        return

    ensure_labels([l for e in todo for l in e["labels"]])

    expected = last_number() + 1
    created = 0
    for e in todo:
        if e["num"] != expected and not ALLOW_MISMATCH:
            sys.exit(
                f"\nSTOP: entry #{e['num']} would become GitHub issue #{expected}. "
                "Fix the file / the ONLY range, or run with allow_mismatch."
            )
        state_reason = "not_planned" if NOT_PLANNED_LABELS & {l.lower() for l in e["labels"]} else "completed"
        print(f"#{e['num']} -> issue #{expected}: {e['title']}  [{', '.join(e['labels'])}] ({state_reason})")
        if not DRY_RUN:
            issue = api("POST", f"/repos/{REPO}/issues",
                        {"title": e["title"], "body": e["desc"], "labels": e["labels"]})
            n = issue["number"]
            if n != e["num"]:
                print(f"  WARNING: created as #{n}, not #{e['num']}")
            time.sleep(PAUSE)
            if e["sol"]:
                api("POST", f"/repos/{REPO}/issues/{n}/comments", {"body": e["sol"]})
                time.sleep(PAUSE)
            api("PATCH", f"/repos/{REPO}/issues/{n}", {"state": "closed", "state_reason": state_reason})
            time.sleep(PAUSE)
            expected = n
        created += 1
        expected += 1
    print(f"\n{created} issue(s) {'would be ' if DRY_RUN else ''}created.")


if __name__ == "__main__":
    main()
