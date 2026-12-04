# github-funding

[![Go Reference](https://pkg.go.dev/badge/github.com/edouard-lopez/github-funding.svg)](https://pkg.go.dev/github.com/edouard-lopez/github-funding)

> Show a **Sponsor** button on every repository of a GitHub user or organization with a single `FUNDING.yml`.

![banner: Fund your work. Build what Matters. (credit: GitHub)](https://github.githubassets.com/images/modules/site/social-cards/sponsors.png)

**:bulb: Did you know?**
> GitHub reads the `FUNDING.yml` and other [community health files][health] from the owner's public `.github` repository.
> It applies to every repository that has no `FUNDING.yml` of its own.

[health]: https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file

`github-funding` finds those per-repository files, so you can remove the redundant ones and rely on a single source of truth! :tada:


- [Install](#install)
- [Usage](#usage)
  - [Agent skill](#agent-skill)
  - [CLI Usage](#cli-usage)
    - [`validate` command](#validate-command)
    - [`list` command](#list-command)
      - [`list` flags](#list-flags)
    - [`apply` command](#apply-command)
      - [`apply` flags](#apply-flags)
    - [`remove` command](#remove-command)
      - [`remove` flags](#remove-flags)
    - [Shell completion](#shell-completion)
    - [Informational commands](#informational-commands)
      - [`version` command](#version-command)
      - [`help` command](#help-command)
- [Contributing](#contributing)
- [License MIT](#license-mit)

## Install

**Requires**: an authenticated [`gh`](https://cli.github.com/) (`gh auth login`).

Download the binary for your system from the [latest release](https://github.com/edouard-lopez/github-funding/releases/latest), or build it with Go:

```sh
go install github.com/edouard-lopez/github-funding/cmd/github-funding@latest
```

## Usage

You provide your own `FUNDING.yml`: the tool **ships no default**, so it never publishes someone else's accounts.
See GitHub's [FUNDING.yml format][funding].

Screenshots are available in [./docs/ directory](./docs/).

### Agent skill

[`skills/github-funding/SKILL.md`](skills/github-funding/SKILL.md) follows the [Agent Skills](https://agentskills.io) format.
It walks you through validate → list → apply → remove, and asks before every change.

```sh
ln -s "$PWD/skills/github-funding" ~/.claude/skills/github-funding   # Claude Code
ln -s "$PWD/skills/github-funding" ~/.agents/skills/github-funding   # Codex, Mistral Vibe
```

Its test prompts live in `skills/github-funding/evals/`.

### CLI Usage

```
github-funding <COMMAND> [OPTIONS]
```

`list`, `remove` and `apply` show a spinner with the time elapsed while they read GitHub, then end with the time spent, such as `⏱ list took 1m10s`.
Both go to stderr, the spinner only in a terminal, so piping the output stays clean.

#### `validate` command

> Validate your `FUNDING.yml` against GitHub's documented format

```sh
github-funding validate FUNDING.yml
github-funding validate https://example.com/FUNDING.yml
```

#### `list` command

> List every `FUNDING.yml` already present for an `<OWNER>` and compare it with the global one

```sh
github-funding list <OWNER> --diff                      # compares with <OWNER>/.github
github-funding list <OWNER> --global FUNDING.yml --diff # compares with your file
```

##### `list` flags

| flag | description |
| ---- | ----------- |
| `--global FILE\|URL` | Compare with this file instead of the owner's `.github/FUNDING.yml`. |
| `--diff` | Print a diff under each differing file: red `-` lines the repository loses, green `+` lines the global file brings. |
| `--forks` | Compare forks instead of skipping them; they keep their 🔀 marker. |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |

#### `apply` command

> Publish your `FUNDING.yml` and other [default community health files][health] to the owner's `.github` repository (preview, then apply)

```sh
github-funding apply <OWNER> --global FUNDING.yml # dry-run
github-funding apply <OWNER> --global FUNDING.yml --yes
github-funding apply <OWNER> --security SECURITY.md \
  --issue-template bug.yml --issue-template https://example.com/config.yml
```

Each flag takes a local file or an http(s) URL, and at least one is required.
Unchanged files are skipped; the others share one pull request.

##### `apply` flags

| flag | publishes |
| ---- | --------- |
| `--global FILE\|URL` | `.github/FUNDING.yml`, after validating it |
| `--accessibility FILE\|URL` | `.github/ACCESSIBILITY.md` |
| `--code-of-conduct FILE\|URL` | `.github/CODE_OF_CONDUCT.md` |
| `--contributing FILE\|URL` | `.github/CONTRIBUTING.md` |
| `--security FILE\|URL` | `.github/SECURITY.md` |
| `--support FILE\|URL` | `.github/SUPPORT.md` |
| `--vulnerability-report FILE\|URL` | `.github/VULNERABILITY_REPORT.yml` |
| `--pull-request-template FILE\|URL` | `.github/pull_request_template.md` |
| `--issue-template FILE\|URL` | `.github/ISSUE_TEMPLATE/` under its file name, `config.yml` included (repeatable) |
| `--discussion-template FILE\|URL` | `.github/DISCUSSION_TEMPLATE/` under its file name (repeatable) |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |
| `--yes` | Apply the changes; without it, this command only previews them. |

#### `remove` command

> Open one pull request per repository to delete its own `FUNDING.yml`, so the global one applies (preview, then apply)

```sh
github-funding remove <OWNER> --all              # dry-run, every removable file
github-funding remove <OWNER> <REPO>... --yes    # only the given repositories
```

##### `remove` flags

| flag | description |
| ---- | ----------- |
| `--global FILE\|URL` | Compare with this file instead of the owner's `.github/FUNDING.yml`. |
| `--all` | Remove every `FUNDING.yml` that is not archived or a skipped fork. |
| `--forks` | Allow removing from forks. |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |
| `--yes` | Apply the changes; without it, this command only previews them. |

#### Shell completion

`github-funding completion SHELL` prints a completion script for commands and flags, with their descriptions.
Load it in the current shell, or save it once so every new shell has it:

```sh
# bash (requires the bash-completion package)
source <(github-funding completion bash)
github-funding completion bash > ~/.local/share/bash-completion/completions/github-funding

# zsh (requires compinit in ~/.zshrc)
source <(github-funding completion zsh)
github-funding completion zsh > "${fpath[1]}/_github-funding"

# fish
github-funding completion fish | source
github-funding completion fish > ~/.config/fish/completions/github-funding.fish
```

Run `github-funding completion SHELL -h` for more options, including PowerShell.

#### Informational commands

##### `version` command

```sh
github-funding version
```

##### `help` command

> Print the commands and their descriptions. Alias `-h` and `--help`.

Use `github-funding COMMAND -h` to print usage, description, and flags for `validate`, `list`, `apply`, or `remove`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on contributing to this project.

## License [MIT](LICENSE)

[health]: https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file
[funding]: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository
