// Package scan finds every FUNDING.yml of a GitHub owner and compares
// each one with the owner's global FUNDING.yml.
package scan

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/edouard-lopez/github-funding/internal/funding"
)

// GlobalRepo is the repository that holds an owner's default community files.
const GlobalRepo = ".github"

// GlobalPath is where GitHub reads the default FUNDING.yml in GlobalRepo.
const GlobalPath = ".github/FUNDING.yml"

// fundingPaths lists every place GitHub reads a repository's FUNDING.yml.
var fundingPaths = []string{GlobalPath, "FUNDING.yml", "docs/FUNDING.yml"}

// ErrNoGlobal means neither the owner nor the caller provided a global file.
var ErrNoGlobal = errors.New("no global FUNDING.yml")

// Repo is the part of a GitHub repository the scan needs.
type Repo struct {
	Name     string
	Archived bool
	Fork     bool
	Private  bool
}

// File is a file read from a repository's default branch.
type File struct {
	Repo    string
	Path    string
	Content []byte
}

// GitHub is the read access the scan needs.
type GitHub interface {
	ListRepos(owner string) ([]Repo, error)
	GetRepo(owner, name string) (repo Repo, found bool, err error)
	// FindFiles reads paths from each repository's default branch, and leaves out the absent ones.
	FindFiles(owner string, repos, paths []string) ([]File, error)
	// Sponsorships tells, for each repository, whether its Sponsor button is on.
	Sponsorships(owner string, repos []string) (map[string]bool, error)
}

// GlobalState describes the owner's GlobalRepo.
type GlobalState string

// States of the owner's GlobalRepo.
const (
	GlobalMissing   GlobalState = "missing"        // no GlobalRepo: apply creates it
	GlobalPrivate   GlobalState = "private"        // GlobalRepo is private: GitHub ignores it
	GlobalNoFunding GlobalState = "no FUNDING.yml" // GlobalRepo exists without FUNDING.yml
	GlobalPresent   GlobalState = "present"        // GlobalRepo is public with FUNDING.yml
)

// Options tune a scan.
type Options struct {
	// Global overrides the owner's global FUNDING.yml as the reference.
	Global []byte
	// IncludeForks compares forks instead of skipping them.
	IncludeForks bool
}

// Row is one FUNDING.yml found in a repository.
type Row struct {
	File   funding.RepoFile
	Status funding.Status
	Diff   funding.LineDiff
}

// Result is the outcome of a scan.
type Result struct {
	Owner     string
	Global    GlobalState
	Reference []byte
	Rows      []Row
	// SponsorshipsOff lists the repositories that hide the Sponsor button.
	SponsorshipsOff []string
}

// Scan lists every FUNDING.yml of the owner and classifies each one.
func Scan(gh GitHub, owner string, opts Options) (Result, error) {
	state, ownerGlobal, err := ReadGlobal(gh, owner)
	if err != nil {
		return Result{}, err
	}
	reference := opts.Global
	if reference == nil {
		reference = ownerGlobal
	}
	if reference == nil {
		return Result{}, ErrNoGlobal
	}
	repos, err := gh.ListRepos(owner)
	if err != nil {
		return Result{}, fmt.Errorf("list repositories of %s: %w", owner, err)
	}
	files, err := findFundingFiles(gh, owner, repos)
	if err != nil {
		return Result{}, err
	}
	off, err := SponsorshipsToChange(gh, owner, repos, true, opts.IncludeForks)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Owner:           owner,
		Global:          state,
		Reference:       reference,
		Rows:            classifyAll(reference, files, opts.IncludeForks),
		SponsorshipsOff: off,
	}, nil
}

// ReadGlobal reads the state and FUNDING.yml of the owner's .github repository.
func ReadGlobal(gh GitHub, owner string) (GlobalState, []byte, error) {
	repo, found, err := gh.GetRepo(owner, GlobalRepo)
	if err != nil {
		return "", nil, fmt.Errorf("read %s/%s: %w", owner, GlobalRepo, err)
	}
	if !found {
		return GlobalMissing, nil, nil
	}
	if repo.Private {
		return GlobalPrivate, nil, nil
	}
	files, err := ReadGlobalFiles(gh, owner, []string{GlobalPath})
	if err != nil {
		return "", nil, err
	}
	content, found := files[GlobalPath]
	if !found {
		return GlobalNoFunding, nil, nil
	}
	return GlobalPresent, content, nil
}

// ReadGlobalFiles reads paths from the owner's GlobalRepo, and leaves out the absent ones.
func ReadGlobalFiles(gh GitHub, owner string, paths []string) (map[string][]byte, error) {
	found, err := gh.FindFiles(owner, []string{GlobalRepo}, paths)
	if err != nil {
		return nil, fmt.Errorf("read %s/%s: %w", owner, GlobalRepo, err)
	}
	files := make(map[string][]byte, len(found))
	for _, file := range found {
		files[file.Path] = file.Content
	}
	return files, nil
}

// A query's latency grows with its size: 8 concurrent queries of 25
// repositories read 200 repositories in the time of one, while staying
// within GitHub's secondary rate limits.
const (
	reposPerQuery        = 25
	maxConcurrentQueries = 8
)

func findFundingFiles(gh GitHub, owner string, repos []Repo) ([]funding.RepoFile, error) {
	repos = slices.DeleteFunc(slices.Clone(repos), func(repo Repo) bool { return repo.Name == GlobalRepo })

	batches := slices.Collect(slices.Chunk(repos, reposPerQuery))
	found := make([][]funding.RepoFile, len(batches))
	errs := make([]error, len(batches))
	slots := make(chan struct{}, maxConcurrentQueries)
	var wg sync.WaitGroup
	for i, batch := range batches {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			found[i], errs[i] = fundingFilesOf(gh, owner, batch)
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return slices.Concat(found...), nil
}

func fundingFilesOf(gh GitHub, owner string, repos []Repo) ([]funding.RepoFile, error) {
	byName := make(map[string]Repo, len(repos))
	names := make([]string, len(repos))
	for i, repo := range repos {
		byName[repo.Name] = repo
		names[i] = repo.Name
	}
	files, err := gh.FindFiles(owner, names, fundingPaths)
	if err != nil {
		return nil, fmt.Errorf("read FUNDING.yml files of %s: %w", owner, err)
	}
	repoFiles := make([]funding.RepoFile, len(files))
	for i, file := range files {
		repo := byName[file.Repo]
		repoFiles[i] = funding.RepoFile{
			Repo: file.Repo, Path: file.Path, Content: file.Content,
			Archived: repo.Archived, Fork: repo.Fork,
		}
	}
	return repoFiles, nil
}

func classifyAll(reference []byte, files []funding.RepoFile, includeForks bool) []Row {
	rows := make([]Row, 0, len(files))
	for _, file := range files {
		compared := file
		compared.Fork = file.Fork && !includeForks // an included fork is compared like any repository
		rows = append(rows, Row{
			File:   file,
			Status: funding.Classify(reference, compared),
			Diff:   funding.Diff(file.Content, reference), // what removing the file changes
		})
	}
	return rows
}
