# AGENTS.md

Go CLI and agent skill that manage `FUNDING.yml` (GitHub Sponsor button) across GitHub owners.
GitHub applies the `FUNDING.yml` of an owner's public `.github` repository to every repository without its own file.
The tool publishes that global file and removes redundant per-repository copies.

## Layout

| Path | Role |
| ---- | ---- |
| `cmd/github-funding` | `main`: wires real `gh` and stdout into `internal/cli` |
| `internal/cli` | [Cobra](https://cobra.dev) commands, one file each: `validate`, `list`, `apply`, `remove`, `version`; Cobra adds `help` and `completion` |
| `internal/funding` | pure logic: `Validate`, `Classify`, `Diff` |
| `internal/health` | catalog of the other default community health files and their `apply` flags |
| `internal/scan` | finds FUNDING.yml of an owner through the `scan.GitHub` interface |
| `internal/plan` | pure planner: turns a scan into actions, previews or applies them via `plan.Changer` |
| `internal/report` | renders a scan as a table with colored icons |
| `internal/spinner` | animates a message with the elapsed time on a terminal |
| `internal/ansi` | colors terminal text, only when enabled |
| `internal/ghcli` | implements `scan.GitHub` and `plan.Changer` by running `gh api` |
| `docs/assets` | README screenshots, one per command: dry-run only, never showing a private repository |
| `skills/github-funding` | portable `SKILL.md` (Agent Skills format) and its eval cases |
| `.claude-plugin` | Claude Code plugin and marketplace manifests for the skill; release-please bumps `plugin.json` version |

## Commands

```sh
golangci-lint run   # vet, staticcheck, gofmt and more, see .golangci.yml
go mod tidy -diff   # must print nothing
go test -race ./...
govulncheck ./...
```

CI runs the same checks on every pull request (`.github/workflows/ci.yml`).
Releases come from Conventional Commits: release-please opens a release PR with the next version and `CHANGELOG.md`.

## Conventions

- Work test-first: write a failing test, watch it fail, then make it pass. Commit at green.
- Keep `funding` and `plan` free of I/O. Tests replace GitHub with fakes of `scan.GitHub`, `plan.Changer` or the `ghcli.Runner`; no test calls GitHub.
- Reach GitHub only through `gh`, so the CLI reuses the user's `gh auth login` and never handles tokens.
- Follow clean code: small functions, intention-revealing names, comments only for the why.
- Use Conventional Commits (`feat(scope): …`, `fix: …`, `ci: …`).
- In workflows, pin every action to a full commit SHA with its version as a comment (`uses: actions/checkout@<sha> # v7`); Dependabot updates both. Set `permissions: {}` at the top and grant each job only what it uses.
- When an AI agent writes a commit or PR, credit it with a `Co-Authored-By:` trailer. Never link to the agent's conversation or session: it can expose private data.

## Product decisions

Keep these unless the maintainer changes them:

- **No default content.** The user always provides their own `FUNDING.yml` and community health files, as a file or URL; never ship or suggest someone's.
- **Dry-run by default.** `apply` and `remove` only preview; `--yes` changes GitHub. The skill asks for confirmation before any `--yes`.
- **Pull requests, not direct commits.** Every change opens one PR per repository, ready for review (not draft), on branch `chore/global-funding-yml`.
- **Settings change directly.** `apply --enable-sponsorships` or `--disable-sponsorships` (with `REPO...` or `--all`) switches each repository's Sponsorships setting with the GraphQL `updateRepository` mutation (no REST endpoint): a setting has no file to propose in a PR. `list` reports the repositories where it is off.
- **Apply before remove,** so no repository loses its Sponsor button in between.
- **Search all three locations** GitHub reads: repository root, `.github/` and `docs/`.
- **Archived repositories are never changed.** Forks are skipped unless `--forks` is passed.
- **A private `.github` repository stops `apply`.** GitHub ignores it; the user decides whether to make it public.
- **Icons:** green ✔ identical (safe to remove), yellow ⚠️ differs, yellow 📦 archived, cyan 🔀 fork.
- The validator follows GitHub's documented keys and rejects the obsolete `lfx_crowdfunding`.

## Gotchas

- This repository uses **SHA-256** object IDs. Only `actions/checkout@v7` or later fetches it: actions that check out on their own, such as `govulncheck-action`, need `repo-checkout: false` (see `.github/workflows/ci.yml`).
- GitHub's code search only covers default branches and indexed repositories: `list` reads files with GraphQL `object(expression: "HEAD:path")` instead, 25 repositories per query and 8 queries at a time (`ghcli.FindFiles`). A call per file took 73 s for 198 repositories; batches take 8 s.
- GraphQL answers HTTP 200 even when it fails: `FindFiles` reads the `errors` field itself.
- `gh api` exits 1 for every HTTP error. `ghcli.ExecGH` adds `--include` and reads the status line, so a 404 is an `*HTTPError`, never matched by its wording. Paginated calls repeat headers per page and skip this.
