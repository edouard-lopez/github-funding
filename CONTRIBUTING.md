# Contributing to GitHub Funding

## Build or run it

Run it without building a binary:

```
go run ./cmd/github-funding help
```

Or build ./github-funding in the repo (.gitignore already excludes it):

```
go build -o github-funding ./cmd/github-funding
```

Or install it on your PATH in ~/go/bin:

```
go install ./cmd/github-funding
```

## Try it safely: everything below only reads, or only previews

Create a test file:

```
# GH_USER is your GitHub username or an organization name
printf 'github: %s\n' "$GH_USER" > /tmp/FUNDING.yml
```

Validate it:

```
./github-funding validate /tmp/FUNDING.yml
```

List every FUNDING.yml on your account and compare it with the test file:

```
./github-funding list $GH_USER --funding /tmp/FUNDING.yml --diff
```

Do the same, also comparing forks (they keep the 🔀 marker):

```
./github-funding list $GH_USER --funding /tmp/FUNDING.yml --forks
```

Preview what apply would do:

```
./github-funding apply $GH_USER --funding /tmp/FUNDING.yml
```

Preview what remove would do:

```
./github-funding remove $GH_USER --all --funding /tmp/FUNDING.yml
```

Check the version:

```
./github-funding version
```

apply and remove print `[dry-run] would …` and change nothing. Only adding `--yes` creates repositories and opens real pull requests, so try `--yes` first on a single throwaway repository. With 198 repositories, list takes about a minute.

## Check exit codes

Help prints to stdout and should give 0:

```
./github-funding --help; echo $?
```

A bad flag prints the error and usage to stderr and should give 2:

```
./github-funding list me --bogus; echo $?
```

## Run the checks, the same as CI

Install [golangci-lint](https://golangci-lint.run/welcome/install/) v2 and `go install golang.org/x/vuln/cmd/govulncheck@latest`, then:

```
golangci-lint run && go mod tidy -diff && go test -race ./... && govulncheck ./...
```

## Release

Write commits as [Conventional Commits](https://www.conventionalcommits.org/): `feat:` bumps the minor version, `fix:` the patch, and `feat!:` the major once past 1.0.
On every push to `main`, [release-please](https://github.com/googleapis/release-please) keeps a release pull request up to date with the next version and its `CHANGELOG.md` entry.
Merging it tags the version and publishes the GitHub release.
[GoReleaser](https://goreleaser.com) then attaches binaries for Linux, macOS and Windows (amd64 and arm64), and the version is requested from the Go proxy so [pkg.go.dev](https://pkg.go.dev/github.com/edouard-lopez/github-funding) lists it.

Try the build locally without publishing anything: `goreleaser release --snapshot --clean`, then look in `dist/`.
