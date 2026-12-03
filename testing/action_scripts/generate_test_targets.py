"""Works out which test projects a pull request should run.

Asks the GitHub API for the pull request's changed files and writes the test
targets to targets.txt, comma-separated:

- internal/services/<name>/ and testing/payloads/jamfpro_<name>/ give the
  target jamfpro_<name>.
- Any other change under internal/ or testing/, or to go.mod, go.sum or
  main.go, can affect every resource, so it adds the targets listed in
  smoke_targets.txt.

An empty targets.txt means nothing in the pull request needs an integration
test. pr-internal-checks-message.yml reads it that way too, so this file is
the one place that decides what needs testing. Writing no file would make the
integration workflow fall through to "all".

Uses only the standard library, so it runs on a bare runner.

Usage:
    python3 testing/action_scripts/generate_test_targets.py \
        --repo-owner <owner> --repo-name <repo> --pr-number <number> \
        --github-token <token>
"""

import argparse
import itertools
import json
import re
import urllib.request
from pathlib import Path

TARGET_PATH = re.compile(
    r"^(?:internal/services/|testing/payloads/jamfpro_)([a-z0-9_]+)/"
)
SHARED_PATH = re.compile(r"^(?:internal/|testing/|go\.mod$|go\.sum$|main\.go$)")
SMOKE_FILE = Path(__file__).with_name("smoke_targets.txt")
PAGE_SIZE = 100
# The files API returns at most this many files for one pull request.
API_FILE_LIMIT = 3000


def get_changed_files(owner, repo, token, pr_number):
    """Returns the changed paths, old names included, and whether that is all."""
    paths = []
    count = 0
    for page in itertools.count(1):
        request = urllib.request.Request(
            f"https://api.github.com/repos/{owner}/{repo}/pulls/{pr_number}"
            f"/files?per_page={PAGE_SIZE}&page={page}",
            headers={
                "Authorization": f"Bearer {token}",
                "Accept": "application/vnd.github+json",
            },
        )
        with urllib.request.urlopen(request, timeout=30) as response:
            files = json.load(response)
        count += len(files)
        for changed in files:
            paths.append(changed["filename"])
            if "previous_filename" in changed:
                paths.append(changed["previous_filename"])
        if len(files) < PAGE_SIZE or count >= API_FILE_LIMIT:
            break
    return paths, count < API_FILE_LIMIT


def read_smoke_targets():
    """Returns the targets in smoke_targets.txt, without comments."""
    lines = SMOKE_FILE.read_text(encoding="utf-8").splitlines()
    return [s for s in (line.strip() for line in lines) if s and s[0] != "#"]


def pick_targets(paths, smoke, complete=True):
    """Maps changed paths to test targets.

    complete is False when the list of paths may be cut short.

    >>> pick_targets(["internal/services/building/a.go", "README.md"], ["s"])
    ['jamfpro_building']
    >>> pick_targets(["testing/payloads/jamfpro_site/site.tf"], ["s"])
    ['jamfpro_site']
    >>> pick_targets(["internal/common/x.go"], ["jamfpro_site"])
    ['jamfpro_site']
    >>> pick_targets(["go.mod"], ["jamfpro_site"])
    ['jamfpro_site']
    >>> pick_targets(["testing/action_scripts/cleanup.py"], ["jamfpro_site"])
    ['jamfpro_site']
    >>> pick_targets(["internal/services/$(id)/a.go"], ["jamfpro_site"])
    ['jamfpro_site']
    >>> pick_targets(["docs/index.md", "tools/go.mod"], ["jamfpro_site"])
    []
    >>> pick_targets(["docs/index.md"], ["jamfpro_site"], complete=False)
    ['jamfpro_site']
    """
    targets = set()
    shared = not complete
    for path in paths:
        target = TARGET_PATH.match(path)
        if target:
            targets.add("jamfpro_" + target.group(1))
        elif SHARED_PATH.match(path):
            shared = True
    if shared:
        targets.update(smoke)
    return sorted(targets)


def main():
    """Writes the pull request's test targets to targets.txt."""
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--repo-owner", required=True, help="Repository owner.")
    parser.add_argument("--repo-name", required=True, help="Repository name.")
    parser.add_argument("--pr-number", required=True, help="Pull request number.")
    parser.add_argument("--github-token", required=True, help="GitHub token.")
    args = parser.parse_args()

    paths, complete = get_changed_files(
        args.repo_owner, args.repo_name, args.github_token, args.pr_number
    )
    targets = pick_targets(paths, read_smoke_targets(), complete)
    if not targets:
        print("no targets found - no integration tests apply to this change")

    with open("targets.txt", "w", encoding="utf-8") as f:
        f.write(",".join(targets))


if __name__ == "__main__":
    main()
