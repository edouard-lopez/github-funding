---
name: github-funding
description: Set up one global FUNDING.yml (GitHub Sponsor button) for a GitHub user or organization, and clean up per-repository FUNDING.yml files that override it. Use whenever the user wants to add, sync, audit, list or remove FUNDING.yml or sponsor buttons across their repositories, or set up a `.github` repository for an owner, even if they do not name FUNDING.yml.
license: MIT
compatibility: Needs the github-funding CLI (Go) and an authenticated gh CLI.
---

# github-funding

GitHub shows a Sponsor button from a `FUNDING.yml`.
A public repository named `.github` can hold a default one for its owner.
GitHub uses that default for every repository **without** its own `FUNDING.yml`.
So one global file is enough, and per-repository copies only override it.

The `github-funding` CLI does the GitHub work; this skill drives the conversation.
The CLI previews every change by default and changes GitHub only with `--yes`.
Run `--yes` only after the user confirms the exact preview, because every change opens pull requests in their repositories.

## 1. Check the tools

```sh
command -v github-funding || go install github.com/edouard-lopez/github-funding/cmd/github-funding@latest
gh auth status
```

If `gh` is not logged in, ask the user to run `gh auth login` and stop.
Creating a `.github` repository in an organization needs owner rights on it.

## 2. Collect the owners

Ask which GitHub users or organizations to handle, if the user did not say.
Accept URLs like `https://github.com/acme-org` and keep only the owner name.
Handle owners one at a time, and finish one before starting the next.

## 3. Get a valid global FUNDING.yml

Use the first source that applies:

1. A file path or content the user gave. Save pasted content to a temporary file.
2. The owner's current `.github/.github/FUNDING.yml`, read with
   `gh api -H "Accept: application/vnd.github.raw" repos/OWNER/.github/contents/.github/FUNDING.yml`.
3. Otherwise ask the user for one. Offer GitHub's format as a starting point: one key per platform (`github`, `patreon`, `open_collective`, `ko_fi`, `tidelift`, `community_bridge`, `liberapay`, `issuehunt`, `polar`, `buy_me_a_coffee`, `thanks_dev`, `custom`).

Then validate it:

```sh
github-funding validate FUNDING.yml
```

If it fails, show the errors, propose a fix, and validate again before going on.

## 4. List what exists

```sh
github-funding list OWNER --funding FUNDING.yml --diff --no-color
```

Show the output to the user as is. The icons mean:

| Icon | Meaning |
| ---- | ------- |
| ✔ | identical to the global file: safe to remove |
| ⚠️ | differs: in the diff, `-` lines are what the repository would lose, `+` lines what the global file brings |
| 📦 | archived repository: read-only, always skipped |
| 🔀 | fork: skipped unless the user asks to include forks (`--forks`); an included fork keeps the 🔀 prefix, since few forks have commits that justify donations |

The first lines show the state of the owner's `.github` repository:

- `➕ missing` or `📝 no FUNDING.yml`: propose to create it (step 5).
- `🔒 private`: GitHub ignores a private `.github` repository. Tell the user, and suggest `gh repo edit OWNER/.github --visibility public --accept-visibility-change-consequences`. Do not run it yourself: making a repository public is the user's call.
- `✔ present`: step 5 only updates it if it differs from the chosen file.

If no repository has its own file, say so: the global file already applies everywhere.

A last `🙈 Sponsor button off in N repositories` line means GitHub hides the button there, whatever `FUNDING.yml` says. Step 7 fixes it.

## 5. Publish the global file first

Publish before removing anything, so no repository loses its Sponsor button in between.

```sh
github-funding apply OWNER --funding FUNDING.yml          # preview
```

Show the preview and ask: "Apply these changes to OWNER?"
Only after a clear yes:

```sh
github-funding apply OWNER --funding FUNDING.yml --yes
```

A missing `.github` repository is created public, then the file arrives through a ready-for-review pull request.
If the user also has other community health files, such as `SECURITY.md` or issue templates, add their flags to the same command (`github-funding apply -h` lists them).
Each flag takes a local file or a URL; never suggest content of your own.
Tell the user to merge that pull request before step 6 takes effect.

## 6. Remove per-repository files

Ask which files to remove, and offer these choices:

- only the ✔ identical ones (nothing changes for visitors),
- all of them, ⚠️ included (`--all`),
- a list of repositories the user picks,
- none.

For ⚠️ files, point at the `-` lines: what will be lost, such as a project-specific Open Collective.

Preview, confirm, then apply:

```sh
github-funding remove OWNER REPO1 REPO2 --funding FUNDING.yml        # preview
github-funding remove OWNER REPO1 REPO2 --funding FUNDING.yml --yes  # after a yes
```

Use `--all` instead of repository names when the user chose all of them.
Add `--forks` only if the user asked to include forks.

## 7. Turn on the Sponsor button

GitHub shows the button only in repositories whose Sponsorships setting is on, and it is off by default.
If step 4 listed repositories with the button off, preview the change:

```sh
github-funding apply OWNER --enable-sponsorships --all   # preview
```

Offer the listed repositories too: the user may pick some (`apply OWNER REPO1 REPO2 --enable-sponsorships`).

Tell the user this changes a repository setting directly, without a pull request, and needs Administration write access.
Ask: "Turn on the Sponsor button in these repositories?" Only after a clear yes:

```sh
github-funding apply OWNER --enable-sponsorships --all --yes
```

To hide the button again, use `--disable-sponsorships` the same way.

Add `--forks` only if the user asked to include forks.

## 8. Report

List the pull request URLs the CLI printed, grouped by owner.
List the repositories whose Sponsor button was turned on.
Remind the user that nothing changes until those pull requests are merged.

## When a command fails

Show the error message as is. Common causes:

- `HTTP 403` or `HTTP 404` on an organization: the token lacks access. Suggest `gh auth refresh -s repo,admin:org`.
- `Reference already exists`: a previous run left the `chore/global-funding-yml` branch. Ask the user whether to delete it with `gh api -X DELETE repos/OWNER/REPO/git/refs/heads/chore/global-funding-yml`, then retry.
