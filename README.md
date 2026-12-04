# github-funding

[![Go Reference](https://pkg.go.dev/badge/github.com/edouard-lopez/github-funding.svg)](https://pkg.go.dev/github.com/edouard-lopez/github-funding)

> Show a **Sponsor** button on every repository of a GitHub user or organization with a single `FUNDING.yml`.

GitHub reads a default `FUNDING.yml` from the owner's public `.github` repository.
It applies to every repository that has no `FUNDING.yml` of its own.
This tool finds those per-repository files, so you can remove the redundant ones.

You provide your own `FUNDING.yml`: the tool ships no default, so it never publishes someone else's accounts.
See GitHub's [FUNDING.yml format][funding].

* [Install](#install)
* [Agent skill](#agent-skill)
* [CLI Usage](#cli-usage)
  * [validate](#validate)
  * [list](#list)
    * [`list` flags](#list-flags)
  * [apply](#apply)
    * [`apply` flags](#apply-flags)
  * [remove](#remove)
    * [`remove` flags](#remove-flags)
  * [version](#version)
  * [help](#help)
* [Contributing](#contributing)
* [License MIT](#license-mit)

## Install

Requires an authenticated [`gh`](https://cli.github.com/) (`gh auth login`).

Download the binary for your system from the [latest release](https://github.com/edouard-lopez/github-funding/releases/latest), or build it with Go:

```sh
go install github.com/edouard-lopez/github-funding/cmd/github-funding@latest
```

## Agent skill

[`skills/github-funding/SKILL.md`](skills/github-funding/SKILL.md) follows the [Agent Skills](https://agentskills.io) format.
It walks you through validate → list → apply → remove, and asks before every change.

```sh
ln -s "$PWD/skills/github-funding" ~/.claude/skills/github-funding   # Claude Code
ln -s "$PWD/skills/github-funding" ~/.agents/skills/github-funding   # Codex, Mistral Vibe
```

Its test prompts live in `skills/github-funding/evals/`.

## CLI Usage

```
github-funding <COMMAND> [OPTIONS]
```

`list`, `remove` and `apply` show a spinner with the time elapsed while they read GitHub, then end with the time spent, such as `⏱ list took 1m10s`.
Both go to stderr, the spinner only in a terminal, so piping the output stays clean.

### validate

> Validate your `FUNDING.yml` against GitHub's documented format

```sh
github-funding validate FUNDING.yml
```

### list

> List every `FUNDING.yml` already present for an `<OWNER>` and compare it with the global one

```sh
github-funding list <OWNER> --diff                      # compares with <OWNER>/.github
github-funding list <OWNER> --global FUNDING.yml --diff # compares with your file
```

#### `list` flags

| flag | description |
| ---- | ----------- |
| `--global FILE` | Compare with `FILE` instead of the owner's `.github/FUNDING.yml`. |
| `--diff` | Print a diff under each differing file: red `-` lines the repository loses, green `+` lines the global file brings. |
| `--forks` | Compare forks instead of skipping them; they keep their 🔀 marker. |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |

### apply

> Publish given `FUNDING.yml` as the owner's global (preview, then apply)

```sh
github-funding apply <OWNER> --global FUNDING.yml # dry-run
github-funding apply <OWNER> --global FUNDING.yml --yes
```

#### `apply` flags

| flag | description |
| ---- | ----------- |
| `--global FILE` | **Required.** Publish `FILE` as the owner's `.github/FUNDING.yml`. |
| `--yes` | Apply the changes; without it, this command only previews them. |

### remove

> Open one pull request per repository to delete its own `FUNDING.yml`, so the global one applies (preview, then apply)

```sh
github-funding remove <OWNER> --all              # dry-run, every removable file
github-funding remove <OWNER> <REPO>... --yes    # only the given repositories
```

#### `remove` flags

| flag | description |
| ---- | ----------- |
| `--global FILE` | Compare with `FILE` instead of the owner's `.github/FUNDING.yml`. |
| `--all` | Remove every `FUNDING.yml` that is not archived or a skipped fork. |
| `--forks` | Allow removing from forks. |
| `--yes` | Apply the changes; without it, this command only previews them. |

### version

```sh
github-funding version
```

### help

> Print the command synopses and descriptions. Alias `help`, `-h`, and `--help`.

Use `github-funding COMMAND -h` to print usage, description, and flags for `validate`, `list`, `apply`, or `remove`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on contributing to this project.

## License [MIT](LICENSE)

[funding]: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository
