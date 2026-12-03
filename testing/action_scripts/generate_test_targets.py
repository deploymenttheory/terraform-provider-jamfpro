"""Works out which test projects a pull request should run.

Asks the GitHub API for the pull request's changed files and writes the test
targets to targets.txt, comma-separated. A change under
internal/services/<name>/ gives the target jamfpro_<name>. Any other change
under internal/ can affect every resource, so it adds the targets listed in
smoke_targets.txt.

An empty targets.txt is a valid result: the workflow then skips the tests.
Writing no file would make the workflow fall through to "all".

Usage:
    python3 testing/action_scripts/generate_test_targets.py \
        --repo-owner <owner> --repo-name <repo> --pr-number <number> \
        --github-token <token>
"""

import argparse
import re
from pathlib import Path

import requests

SERVICE_PATH = re.compile(r"^internal/services/([a-z0-9_]+)/")
SMOKE_FILE = Path(__file__).with_name("smoke_targets.txt")
# The files API returns at most this many files for one pull request.
API_FILE_LIMIT = 3000


def get_changed_files(owner, repo, token, pr_number):
    """Returns every changed path in the pull request, old names included."""
    url = (
        f"https://api.github.com/repos/{owner}/{repo}"
        f"/pulls/{pr_number}/files?per_page=100"
    )
    paths = []
    while url:
        resp = requests.get(
            url, headers={"Authorization": f"Bearer {token}"}, timeout=30
        )
        resp.raise_for_status()
        for changed in resp.json():
            paths.append(changed["filename"])
            if "previous_filename" in changed:
                paths.append(changed["previous_filename"])
        url = resp.links.get("next", {}).get("url")
    return paths


def read_smoke_targets():
    """Returns the targets in smoke_targets.txt, without comments."""
    lines = SMOKE_FILE.read_text(encoding="utf-8").splitlines()
    return [s for s in (line.strip() for line in lines) if s and s[0] != "#"]


def pick_targets(paths, smoke, complete=True):
    """Maps changed paths to test targets.

    complete is False when the list of paths may be cut short.

    >>> pick_targets(["internal/services/building/a.go", "README.md"], ["s"])
    ['jamfpro_building']
    >>> pick_targets(["internal/common/x.go"], ["jamfpro_site"])
    ['jamfpro_site']
    >>> pick_targets(["internal/services/$(id)/a.go"], ["jamfpro_site"])
    ['jamfpro_site']
    >>> pick_targets(["docs/index.md"], ["jamfpro_site"])
    []
    >>> pick_targets(["docs/index.md"], ["jamfpro_site"], complete=False)
    ['jamfpro_site']
    """
    targets = set()
    shared = not complete
    for path in paths:
        service = SERVICE_PATH.match(path)
        if service:
            targets.add("jamfpro_" + service.group(1))
        elif path.startswith("internal/"):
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

    paths = get_changed_files(
        args.repo_owner, args.repo_name, args.github_token, args.pr_number
    )
    targets = pick_targets(
        paths, read_smoke_targets(), complete=len(paths) < API_FILE_LIMIT
    )
    if not targets:
        print("no targets found - no integration tests apply to this change")

    with open("targets.txt", "w", encoding="utf-8") as f:
        f.write(",".join(targets))


if __name__ == "__main__":
    main()
