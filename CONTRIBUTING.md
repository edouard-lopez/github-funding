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
printf 'github: $GH_USER\n' > /tmp/FUNDING.yml
```

Validate it:

```
./github-funding validate /tmp/FUNDING.yml
```

List every FUNDING.yml on your account and compare it with the test file:

```
./github-funding list $GH_USER --global /tmp/FUNDING.yml --diff
```

Do the same, also comparing forks (they keep the 🔀 marker):

```
./github-funding list $GH_USER --global /tmp/FUNDING.yml --forks
```

Preview what apply would do:

```
./github-funding apply $GH_USER --global /tmp/FUNDING.yml
```

Preview what remove would do:

```
./github-funding remove $GH_USER --all --global /tmp/FUNDING.yml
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

Run the automated tests, the same as CI:

```
gofmt -l . && go vet ./... && go test -race ./...
```

Baked for 9s · done 22:18
