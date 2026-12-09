"""Works out which test projects a pull request should run.

Asks the GitHub API for the pull request's changed files and writes the test
targets to targets.txt, comma-separated:

- internal/services/<name>/ and testing/payloads/jamfpro_<name>/ give the
  target jamfpro_<name>.
- Any other change under internal/ or testing/, or to go.mod, go.sum or
  main.go, can affect every resource, so it adds the targets listed in
  smoke_targets.txt.

It also writes smoke.txt, in the same form: the targets that are there only
because of the second rule. provider-integration-test.yml names their jobs
"Smoke test".

An empty targets.txt means nothing in the pull request needs an integration
test. pr-internal-checks-message.yml reads it that way too, so this file is
the one place that decides what needs testing. Writing no file would make the
integration workflow fall through to "all".

With --from-fork it exits with status 3, and writes nothing, when the pull
request changes testing/action_scripts/. Those scripts drive the sandbox, so
a fork may not change them. pr-internal-checks.yml and
pr-internal-checks-message.yml run the default branch's copy with that flag.

Uses only the standard library, so it runs on a bare runner.

Usage:
    python3 testing/action_scripts/generate_test_targets.py \
        --repo-owner <owner> --repo-name <repo> --pr-number <number> \
        --github-token <token> [--from-fork]
"""

import argparse
import itertools
import json
import re
import sys
import urllib.request
from pathlib import Path

TARGET_PATH = re.compile(
    r"^(?:internal/services/|testing/payloads/jamfpro_)([a-z0-9_]+)/"
)
SHARED_PATH = re.compile(r"^(?:internal/|testing/|go\.mod$|go\.sum$|main\.go$)")
HARNESS_PATH = "testing/action_scripts/"
BLOCKED_EXIT = 3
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


def changes_test_scripts(paths, complete=True):
    """Reports whether the paths include the scripts that run the tests.

    complete is False when the list of paths may be cut short.

    >>> changes_test_scripts(["testing/action_scripts/cleanup.py"])
    True
    >>> changes_test_scripts(["testing/payloads/jamfpro_site/site.tf"])
    False
    >>> changes_test_scripts([], complete=False)
    True
    """
    return not complete or any(p.startswith(HARNESS_PATH) for p in paths)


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


def pick_smoke_only(paths, smoke, complete=True):
    """Returns the targets picked only because shared code changed.

    >>> pick_smoke_only(["internal/common/x.go"], ["jamfpro_site"])
    ['jamfpro_site']
    >>> pick_smoke_only(
    ...     ["go.mod", "internal/services/site/a.go"],
    ...     ["jamfpro_script", "jamfpro_site"],
    ... )
    ['jamfpro_script']
    >>> pick_smoke_only(["internal/services/site/a.go"], ["jamfpro_script"])
    []
    """
    direct = pick_targets(paths, [], complete)
    return [t for t in pick_targets(paths, smoke, complete) if t not in direct]


def main():
    """Writes the pull request's test targets to targets.txt and smoke.txt."""
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--repo-owner", required=True, help="Repository owner.")
    parser.add_argument("--repo-name", required=True, help="Repository name.")
    parser.add_argument("--pr-number", required=True, help="Pull request number.")
    parser.add_argument("--github-token", required=True, help="GitHub token.")
    parser.add_argument(
        "--from-fork",
        action="store_true",
        help=f"Exit {BLOCKED_EXIT} if the pull request changes {HARNESS_PATH}",
    )
    args = parser.parse_args()

    paths, complete = get_changed_files(
        args.repo_owner, args.repo_name, args.github_token, args.pr_number
    )
    if args.from_fork and changes_test_scripts(paths, complete):
        print(f"blocked: a fork may not change {HARNESS_PATH}")
        sys.exit(BLOCKED_EXIT)
    smoke = read_smoke_targets()
    targets = pick_targets(paths, smoke, complete)
    if not targets:
        print("no targets found - no integration tests apply to this change")

    with open("targets.txt", "w", encoding="utf-8") as f:
        f.write(",".join(targets))
    with open("smoke.txt", "w", encoding="utf-8") as f:
        f.write(",".join(pick_smoke_only(paths, smoke, complete)))


if __name__ == "__main__":
    main()
