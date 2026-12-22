# github-funding

[![CI](https://github.com/edouard-lopez/github-funding/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/edouard-lopez/github-funding/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/edouard-lopez/github-funding.svg)](https://pkg.go.dev/github.com/edouard-lopez/github-funding)

> Show a **Sponsor** button on every repository of a GitHub user or organization with a single `FUNDING.yml`.

![banner: Fund your work. Build what Matters. (credit: GitHub)](https://github.githubassets.com/images/modules/site/social-cards/sponsors.png)

**:bulb: Did you know?**
> GitHub reads the `FUNDING.yml` and other [community health files][health] from the owner's public `.github` repository.
> They apply to every repository without its own copy.
>
> `github-funding` publishes these files, then finds and removes redundant copies of `FUNDING.yml`: one source of truth! :tada:

[health]: https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file

* [Install](#install)
  * [With `go`](#with-go)
  * [Prebuilt binary](#prebuilt-binary)
* [Least privilege](#least-privilege)
* [Usage](#usage)
  * [Agent skill](#agent-skill)
  * [CLI Usage](#cli-usage)
    * [`validate` command](#validate-command)
    * [`list` command](#list-command)
      * [`list` flags](#list-flags)
    * [`apply` command](#apply-command)
      * [Enable _Sponsorships_ visibility](#enable-sponsorships-visibility)
      * [`apply` flags](#apply-flags)
    * [`remove` command](#remove-command)
      * [`remove` flags](#remove-flags)
    * [Shell completion](#shell-completion)
      * [Fish](#fish)
      * [Bash](#bash)
      * [Zsh](#zsh)
    * [Informational commands](#informational-commands)
      * [`version` command](#version-command)
      * [`help` command](#help-command)
* [Contributing](#contributing)
* [License MIT](#license-mit)

## Install

**requires**: an authenticated [`gh`](https://cli.github.com/) (`gh auth login`). The tool reaches GitHub through it and never handles tokens.

### With `go`

**requires**: Go `≥1.24`

```sh
❯ go install github.com/edouard-lopez/github-funding/cmd/github-funding@latest
```

<details>
<summary>Configure your <code>$PATH</code></summary>

Add `$(go env GOPATH)/bin` (usually `~/go/bin`) to your `PATH`, then check with `github-funding version`.

</details>

### Prebuilt binary

Download the archive for your system from the [latest release](https://github.com/edouard-lopez/github-funding/releases/latest): Linux, macOS or Windows, `amd64` or `arm64`.

<details>
<summary>With <code>gh</code>, for example on Linux amd64:</summary>

```sh
❯ gh release download \
    --repo edouard-lopez/github-funding \
    --pattern '*linux_amd64.tar.gz' \
    --pattern checksums.txt
❯ sha256sum --check --ignore-missing checksums.txt
❯ gh attestation verify github-funding_*_linux_amd64.tar.gz \
    --repo edouard-lopez/github-funding  # releases after v1.2.1
❯ tar -xzf github-funding_*_linux_amd64.tar.gz github-funding
❯ mv github-funding $HOME/.local/bin/
```

</details>

## Least privilege

`gh auth login` grants the `repo` scope: any program that runs `gh` can write to every repository you can push to.
Instead, give each run a [fine-grained personal access token][fine-grained-pat] through `GH_TOKEN`, which `gh` reads before its stored login:

```sh
❯ GH_TOKEN=github_pat_… github-funding list <OWNER> --funding FUNDING.yml
```

| Command | Repository access | Permissions |
| ------- | ----------------- | ----------- |
| `validate` | none for a local file | none |
| `list` | All repositories (it lists them) | Metadata: read, Contents: read, Administration: read (Sponsor buttons) |
| `remove` | the repositories to clean | Metadata: read, Contents: read and write, Pull requests: read and write |
| `apply` | the `.github` repository | Metadata: read, Contents: read and write, Pull requests: read and write |
| `apply` when `.github` is missing | All repositories (to create it) | the `apply` ones, plus Administration: read and write |
| `apply --enable-sponsorships` or `--disable-sponsorships` | All repositories (it lists them) | Metadata: read, Administration: read and write |

<details>
<summary>Fine-grained token <strong>recommendations</strong></summary>

* A fine-grained token covers **one owner**: create one per user or organization.
* Pick a **short expiration**, such as 7 days, and revoke the token after the run.
* An organization can forbid fine-grained tokens or require approval: check its settings first.
* Give Administration write only to the runs that need it: creating `.github` or changing sponsorships.

</details>

## Usage

> You provide your own `FUNDING.yml` or other health files (see [GitHub's format][funding]): the tool **ships no default**, so it never publishes someone else's accounts.

### Agent skill

[`skills/github-funding/SKILL.md`](skills/github-funding/SKILL.md) follows the [Agent Skills](https://agentskills.io) format.
It walks you through `validate` → `list` → `apply` → `remove`, and asks before every change.

Install it in Claude Code as a plugin, which also brings updates:

```
/plugin install github-funding --marketplace edouard-lopez/github-funding
```

Or install it for any agent (Codex, Cursor, Mistral Vibe…) with [skills.sh](https://skills.sh):

```sh
❯ npx skills add edouard-lopez/github-funding
```

Or with `gh` `≥2.90`, for [any agent it supports][gh-skill]:

```sh
❯ gh skill install edouard-lopez/github-funding github-funding --scope user --agent codex
```

Its test prompts live in `skills/github-funding/evals/`.

### CLI Usage

> Non-destructive by default, you need to add `--yes` to actually apply changes.

```
❯ github-funding <COMMAND> [OPTIONS]
```

Spinner and the time spent are printed to `stderr`, so piped output stays clean.

#### `validate` command

> Validate your `FUNDING.yml` against GitHub's documented format

```sh
❯ github-funding validate FUNDING.yml
❯ github-funding validate https://example.com/FUNDING.yml
```

![`validate` confirms that FUNDING.yml is valid](docs/assets/github-funding-validate.webp)

#### `list` command

> List every `FUNDING.yml` of an `<OWNER>` and compare it with the global one

```sh
❯ github-funding list <OWNER> --diff                # compare with <OWNER>/.github
❯ github-funding list <OWNER> --funding FUNDING.yml # compare with your file
```

![`list` compares each FUNDING.yml with the global one, then names the repositories whose Sponsor button is off](docs/assets/github-funding-list.webp)

If `<OWNER>/.github` has no `FUNDING.yml` yet, `list` and `remove` need `--funding`.

##### `list` flags

| flag | description |
| ---- | ----------- |
| `--funding FILE\|URL` | Compare with this file instead of the owner's `.github/FUNDING.yml`. |
| `--diff` | Print a diff under each differing file: red `-` lines the repository loses, green `+` lines the global file brings. |
| `--forks` | Compare forks instead of skipping them; they keep their 🔀 marker. |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |

#### `apply` command

> Publish your `FUNDING.yml` and other [default community health files][health] to the owner's `.github` repository

```sh
❯ github-funding apply <OWNER> --funding FUNDING.yml       # preview
❯ github-funding apply <OWNER> --funding FUNDING.yml --yes # open the pull request
❯ github-funding apply <OWNER> --security SECURITY.md \
                               --issue-template bug.yml \
                               --issue-template https://example.com/config.yml
```

![`apply` previews the repository it would create and the pull request it would open](docs/assets/github-funding-apply.webp)

* Require at least one file or sponsorships flag ;
* **Publishes** in a pull request ;
* **Skips** unchanged files.

##### Enable _Sponsorships_ visibility

> GitHub shows the _Sponsor_ button only in repositories whose **Sponsorships** setting (_Settings → General → Features_) is `on`; as it **is `off` by default, you will need to use `--enable-sponsorships` to turn it on.**
`apply` can switch it, directly and without a pull request:

```sh
❯ github-funding apply <OWNER> --enable-sponsorships --all            # preview, every repository
❯ github-funding apply <OWNER> <REPO>... --disable-sponsorships --yes # only the given repositories
```

It skips archived repositories, forks (unless `--forks` is used) and the `.github` repository.

##### `apply` flags

| flag | publishes or does |
| ---- | --------- |
| `--funding FILE\|URL` | `.github/FUNDING.yml`, after validating it |
| `--accessibility FILE\|URL` | `.github/ACCESSIBILITY.md` |
| `--code-of-conduct FILE\|URL` | `.github/CODE_OF_CONDUCT.md` |
| `--contributing FILE\|URL` | `.github/CONTRIBUTING.md` |
| `--security FILE\|URL` | `.github/SECURITY.md` |
| `--support FILE\|URL` | `.github/SUPPORT.md` |
| `--vulnerability-report FILE\|URL` | `.github/VULNERABILITY_REPORT.yml` |
| `--pull-request-template FILE\|URL` | `.github/pull_request_template.md` |
| `--issue-template FILE\|URL` | `.github/ISSUE_TEMPLATE/` under its file name, `config.yml` included (repeatable) |
| `--discussion-template FILE\|URL` | `.github/DISCUSSION_TEMPLATE/` under its file name (repeatable) |
| `--enable-sponsorships` | Turn on the Sponsor button of `<REPO>...` or `--all`. |
| `--disable-sponsorships` | Turn off the Sponsor button of `<REPO>...` or `--all`. |
| `--all` | With a sponsorships flag, target every repository but archived ones and forks. |
| `--forks` | With a sponsorships flag, target forks too. |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |
| `--yes` | Apply the changes; without it, this command only previews them. |

#### `remove` command

> Open one pull request per repository to delete its own `FUNDING.yml`, so the global one applies

```sh
❯ github-funding remove <OWNER> --all           # preview every removable file
❯ github-funding remove <OWNER> <REPO>... --yes # only the given repositories
```

![`remove` previews one pull request per repository](docs/assets/github-funding-remove.webp)

##### `remove` flags

| flag | description |
| ---- | ----------- |
| `--funding FILE\|URL` | Compare with this file instead of the owner's `.github/FUNDING.yml`. |
| `--all` | Remove every `FUNDING.yml` that is not archived or a skipped fork. |
| `--forks` | Allow removing from forks. |
| `--no-color` | Disable colors (also off when piped or with `NO_COLOR` set). |
| `--yes` | Apply the changes; without it, this command only previews them. |

#### Shell completion

`github-funding completion <SHELL>` prints a completion script for `fish`, `bash`, `zsh` or `powershell`.

##### Fish

```fish
github-funding completion fish > $__fish_config_dir/completions/github-funding.fish
source $__fish_config_dir/completions/github-funding.fish
```

##### Bash

**requirements:** `bash-completion` package

```sh
github-funding completion bash > ~/.local/share/bash-completion/completions/github-funding
source ~/.local/share/bash-completion/completions/github-funding
```

##### Zsh

**requirements:** `compinit` in `~/.zshrc`

```sh
github-funding completion zsh > "${fpath[1]}/_github-funding"
source "${fpath[1]}/_github-funding"
```

#### Informational commands

##### `version` command

```sh
github-funding version
```

##### `help` command

```sh
❯ github-funding help         # every command and its description
❯ github-funding <COMMAND> -h # usage and flags of a command
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) to contribute, and [RELEASE.md](RELEASE.md) for how releases are made.

## License [MIT](LICENSE)

[funding]: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository
[fine-grained-pat]: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens
[gh-skill]: https://cli.github.com/manual/gh_skill_install
