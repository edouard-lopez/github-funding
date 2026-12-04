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
var ErrNoGlobal = errors.New("no global FUNDING.yml: pass one with --funding")

// Repo is the part of a GitHub repository the scan needs.
type Repo struct {
	Name     string
	Archived bool
	Fork     bool
	Private  bool
}

// GitHub is the read access the scan needs.
type GitHub interface {
	ListRepos(owner string) ([]Repo, error)
	GetRepo(owner, name string) (repo Repo, found bool, err error)
	GetFile(owner, repo, path string) (content []byte, found bool, err error)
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
	files, err := findFundingFiles(gh, owner)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Owner:     owner,
		Global:    state,
		Reference: reference,
		Rows:      classifyAll(reference, files, opts.IncludeForks),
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
	content, found, err := gh.GetFile(owner, GlobalRepo, GlobalPath)
	if err != nil {
		return "", nil, fmt.Errorf("read %s/%s/%s: %w", owner, GlobalRepo, GlobalPath, err)
	}
	if !found {
		return GlobalNoFunding, nil, nil
	}
	return GlobalPresent, content, nil
}

// maxConcurrentRepos bounds parallel gh calls, to stay within GitHub's
// secondary rate limits while hiding most of each call's latency.
const maxConcurrentRepos = 8

// ReadGlobalFiles reads paths from the owner's GlobalRepo, and leaves out the absent ones.
func ReadGlobalFiles(gh GitHub, owner string, paths []string) (map[string][]byte, error) {
	files := make(map[string][]byte, len(paths))
	for _, path := range paths {
		content, found, err := gh.GetFile(owner, GlobalRepo, path)
		if err != nil {
			return nil, fmt.Errorf("read %s/%s/%s: %w", owner, GlobalRepo, path, err)
		}
		if found {
			files[path] = content
		}
	}
	return files, nil
}

func findFundingFiles(gh GitHub, owner string) ([]funding.RepoFile, error) {
	repos, err := gh.ListRepos(owner)
	if err != nil {
		return nil, fmt.Errorf("list repositories of %s: %w", owner, err)
	}
	repos = slices.DeleteFunc(slices.Clone(repos), func(repo Repo) bool { return repo.Name == GlobalRepo })

	found := make([][]funding.RepoFile, len(repos))
	errs := make([]error, len(repos))
	slots := make(chan struct{}, maxConcurrentRepos)
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			found[i], errs[i] = fundingFilesOf(gh, owner, repo)
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return slices.Concat(found...), nil
}

func fundingFilesOf(gh GitHub, owner string, repo Repo) ([]funding.RepoFile, error) {
	var files []funding.RepoFile
	for _, path := range fundingPaths {
		content, found, err := gh.GetFile(owner, repo.Name, path)
		if err != nil {
			return nil, fmt.Errorf("read %s/%s/%s: %w", owner, repo.Name, path, err)
		}
		if found {
			files = append(files, funding.RepoFile{
				Repo: repo.Name, Path: path, Content: content,
				Archived: repo.Archived, Fork: repo.Fork,
			})
		}
	}
	return files, nil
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
