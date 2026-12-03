# github-funding

> Show a **Sponsor** button on every repository of a GitHub user or organization with a single `FUNDING.yml`.

GitHub reads a default `FUNDING.yml` from the owner's public `.github` repository.
It applies to every repository that has no `FUNDING.yml` of its own.
This tool finds those per-repository files, so you can remove the redundant ones.

You provide your own `FUNDING.yml`: the tool ships no default, so it never publishes someone else's accounts.
See GitHub's [FUNDING.yml format][funding].

## Install

Requires Go and an authenticated [`gh`](https://cli.github.com/) (`gh auth login`).

```sh
go install github.com/edouard-lopez/github-funding/cmd/github-funding@latest
```

## Usage

### Check your `FUNDING.yml`

Validate your `FUNDING.yml` against GitHub's documented format

```sh
github-funding validate FUNDING.yml
```

### List every `FUNDING.yml` already present

List every `FUNDING.yml` already present for an `<OWNER>` and compare it with the global one

```sh
github-funding list <OWNER> --diff                      # compares with <OWNER>/.github
github-funding list <OWNER> --global FUNDING.yml --diff # compares with your file
```

### Publish your new `FUNDING.yml`

Publish given `FUNDING.yml` as the owner's global (preview, then apply)

```sh
github-funding apply <OWNER> --global FUNDING.yml # dry-run
github-funding apply <OWNER> --global FUNDING.yml --yes
```

### Remove redundant `FUNDING.yml`

Open one pull request per repository to delete its own `FUNDING.yml`, so the global one applies (preview, then apply)

```sh
github-funding remove <OWNER> --all              # dry-run, every removable file
github-funding remove <OWNER> <REPO>... --yes    # only the given repositories
```

### Flags

| Command | Flag | Effect |
| ------- | ---- | ------ |
| `list`, `remove` | `--global FILE` | Compare with `FILE` instead of the owner's `.github/FUNDING.yml` |
| `list` | `--diff` | Print a diff under each differing file |
| `list` | `--forks` | Compare forks instead of skipping them; they keep their 🔀 marker |
| `list` | `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set) |
| `remove` | `--all` | Remove every `FUNDING.yml` that is not archived or a skipped fork |
| `remove` | `--forks` | Allow removing from forks |
| `apply` | `--global FILE` | **Required.** Publish `FILE` as the owner's `.github/FUNDING.yml` |
| `remove`, `apply` | `--yes` | Apply the changes; without it, only preview them |

Flags go before or after the arguments, with one or two dashes.
`github-funding COMMAND -h` prints the same reference.

## Agent skill

[`skills/github-funding/SKILL.md`](skills/github-funding/SKILL.md) follows the [Agent Skills](https://agentskills.io) format.
It walks you through validate → list → apply → remove, and asks before every change.

```sh
ln -s "$PWD/skills/github-funding" ~/.claude/skills/github-funding   # Claude Code
ln -s "$PWD/skills/github-funding" ~/.agents/skills/github-funding   # Codex, Mistral Vibe
```

Its test prompts live in `skills/github-funding/evals/`.

## Develop

```sh
go test -race ./...
```

## License [MIT](LICENSE)

[funding]: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository
