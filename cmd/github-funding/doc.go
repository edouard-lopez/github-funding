// Command github-funding shows a Sponsor button on every repository of a
// GitHub user or organization with a single FUNDING.yml, and publishes the
// other default community health files the same way.
//
// GitHub reads a default FUNDING.yml, and other [community health files],
// from the owner's public .github repository. They apply to every repository
// that has no file of its own. github-funding publishes those files and finds
// the redundant per-repository copies, so you can remove them.
//
// You always provide your own files: the tool ships no default, so it never
// publishes someone else's accounts. See GitHub's [FUNDING.yml format].
//
// # Install
//
// Download a binary from the [latest release], or build it with Go:
//
//	go install github.com/edouard-lopez/github-funding/cmd/github-funding@latest
//
// github-funding reaches GitHub through an authenticated [gh] CLI
// (gh auth login), and never handles tokens itself.
//
// # Usage
//
//	github-funding <COMMAND> [OPTIONS]
//
// apply and remove only preview their changes unless --yes is set. Every
// file change opens a ready-for-review pull request, never a direct commit.
// The Sponsorships setting is the exception: a setting has no file to
// propose, so apply changes it directly.
//
// # Validate a FUNDING.yml
//
// Check a file or URL against GitHub's documented keys:
//
//	github-funding validate FUNDING.yml
//
// # List the FUNDING.yml files of an owner
//
// List every FUNDING.yml of OWNER's repositories, in the repository root,
// .github/ and docs/, and compare each with the global one:
//
//	github-funding list OWNER --diff                       # compare with OWNER/.github
//	github-funding list OWNER --funding FUNDING.yml --diff # compare with your file
//
// Flags:
//   - --funding FILE|URL: compare with it instead of the owner's .github/FUNDING.yml.
//   - --diff: print a diff under each differing file.
//   - --forks: compare forks instead of skipping them.
//   - --no-color: disable colors (also off when piped or with NO_COLOR set).
//
// # Publish community health files
//
// Publish files to OWNER/.github, creating the repository if needed:
//
//	github-funding apply OWNER --funding FUNDING.yml       # preview
//	github-funding apply OWNER --funding FUNDING.yml --yes # open the pull request
//	github-funding apply OWNER --security SECURITY.md \
//	  --issue-template bug.yml --issue-template https://example.com/config.yml
//
// Each file flag takes a local file or an http(s) URL. Give at least one,
// or a sponsorships flag. Unchanged files are skipped; the others share one pull request.
//
// --funding replaces --global, which still works in list, apply and remove
// but prints a deprecation warning.
//
// A FUNDING.yml only fills the Sponsor button: GitHub shows it only in
// repositories whose Sponsorships setting is on, and it is off by default.
// Turn it on or off in the given repositories, or in all of them:
//
//	github-funding apply OWNER --enable-sponsorships --all         # preview
//	github-funding apply OWNER REPO... --disable-sponsorships --yes
//
// Archived repositories, forks and the .github repository are skipped.
//
// Flags:
//   - --funding FILE|URL: .github/FUNDING.yml, after validating it.
//   - --accessibility FILE|URL: .github/ACCESSIBILITY.md.
//   - --code-of-conduct FILE|URL: .github/CODE_OF_CONDUCT.md.
//   - --contributing FILE|URL: .github/CONTRIBUTING.md.
//   - --security FILE|URL: .github/SECURITY.md.
//   - --support FILE|URL: .github/SUPPORT.md.
//   - --vulnerability-report FILE|URL: .github/VULNERABILITY_REPORT.yml.
//   - --pull-request-template FILE|URL: .github/pull_request_template.md.
//   - --issue-template FILE|URL: .github/ISSUE_TEMPLATE/, under its file name (repeatable).
//   - --discussion-template FILE|URL: .github/DISCUSSION_TEMPLATE/, under its file name (repeatable).
//   - --enable-sponsorships: turn on the Sponsor button of REPO... or --all.
//   - --disable-sponsorships: turn off the Sponsor button of REPO... or --all.
//   - --all: with a sponsorships flag, target every repository but archived ones and forks.
//   - --forks: with a sponsorships flag, target forks too.
//   - --no-color: disable colors (also off when piped or with NO_COLOR set).
//   - --yes: apply the changes instead of previewing them.
//
// # Remove redundant FUNDING.yml files
//
// Open one pull request per repository to delete its own FUNDING.yml, so the
// global one applies. Publish the global file first, so no repository loses
// its Sponsor button in between:
//
//	github-funding remove OWNER --all            # preview every removable file
//	github-funding remove OWNER REPO... --yes    # only the given repositories
//
// Archived repositories are never changed.
//
// Flags:
//   - --funding FILE|URL: compare with it instead of the owner's .github/FUNDING.yml.
//   - --all: remove every FUNDING.yml that is not archived or a skipped fork.
//   - --forks: allow removing from forks.
//   - --no-color: disable colors (also off when piped or with NO_COLOR set).
//   - --yes: apply the changes instead of previewing them.
//
// # Shell completion
//
// Print a completion script for bash, zsh, fish or powershell, and load it:
//
//	github-funding completion fish | source
//	source <(github-funding completion bash)
//
// # Other commands
//
//	github-funding version        # print the version
//	github-funding help           # print every command and its description
//	github-funding COMMAND -h     # print a command's usage and flags
//
// [community health files]: https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file
// [FUNDING.yml format]: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository
// [latest release]: https://github.com/edouard-lopez/github-funding/releases/latest
// [gh]: https://cli.github.com/
package main
