package readers

import (
	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/pkg/errors"
	"io"
	"regexp"
)

var repoExp, _ = regexp.Compile(`(?P<repoURL>.*\.git)(?P<path>[^(@|#)?]+)(?P<hashBranch>(@|#)?)(?P<ref>.*)`)

type GitReader struct {
	path            string
	repoURL         string
	refName         string
	branchName      string
	isRefCommitHash bool
}

func NewGitReader(path string) *GitReader {
	params := getParams(repoExp, path)
	branchName := "" // empty means the remote HEAD
	refName := ""
	isRefCommitHash := false
	if params["hashBranch"] == "#" {
		refName = params["ref"]
		isRefCommitHash = true
	} else if params["hashBranch"] == "@" {
		branchName = params["ref"]
	}

	return &GitReader{
		path:            params["path"],
		repoURL:         params["repoURL"],
		refName:         refName,
		branchName:      branchName,
		isRefCommitHash: isRefCommitHash,
	}
}

func (g *GitReader) Read() ([]byte, error) {
	memFS := memfs.New()
	var r *git.Repository
	var err error

	options := &git.CloneOptions{URL: g.repoURL}
	if g.branchName != "" {
		options.ReferenceName = plumbing.NewBranchReferenceName(g.branchName)
	}
	r, err = git.Clone(memory.NewStorage(), memFS, options)
	if err != nil {
		if err.Error() == "reference not found" {
			r, err = git.Clone(memory.NewStorage(), memFS, &git.CloneOptions{
				URL:           g.repoURL,
				ReferenceName: plumbing.NewTagReferenceName(g.branchName),
			})
			if err != nil {
				return nil, err
			}
		} else {
			return nil, errors.Wrapf(err, "clone with branch %s", g.branchName)
		}
	}

	if g.isRefCommitHash {
		w, _ := r.Worktree()
		if err = w.Checkout(&git.CheckoutOptions{Hash: plumbing.NewHash(g.refName)}); err != nil {
			return nil, errors.Wrapf(err, "checkout with ref %s", g.refName)
		}
	}

	file, err := memFS.Open(g.path)
	if err != nil {
		return nil, err
	}

	return io.ReadAll(file)
}

func getParams(regex *regexp.Regexp, str string) map[string]string {
	match := regex.FindStringSubmatch(str)

	results := map[string]string{}
	for i, name := range match {
		results[regex.SubexpNames()[i]] = name
	}
	return results
}
