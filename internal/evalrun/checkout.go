// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// makeCheckout builds a throwaway repository at wt with commit checked out,
// detached, and returns the resolved sha. The new repository reads repo's
// objects through an alternates file (what `git clone --shared` does) and
// copies its tags; it has no remote, branch, hook, template or local config of
// repo, and nothing is written to repo. Unlike a clone it also reaches a
// commit that no ref names, and works from a shallow repository.
func (g gitRunner) makeCheckout(ctx context.Context, repo, commit, wt string) (string, error) {
	sha, err := g.output(ctx, repo, "rev-parse", "--verify", "--quiet", commit+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("resolve commit: %w%s", err, g.sourceHint(ctx, repo))
	}
	if err := g.initShared(ctx, repo, wt); err != nil {
		return "", fmt.Errorf("checkout: %w", err)
	}
	if _, err := g.output(ctx, wt, "checkout", "-q", "--detach", sha); err != nil {
		return "", fmt.Errorf("checkout: %w%s", err, g.sourceHint(ctx, repo))
	}
	// git checkout exits 0 when a file's object is missing; it only skips it.
	missing, err := g.output(ctx, wt, "ls-files", "--deleted")
	if err != nil {
		return "", fmt.Errorf("checkout: %w", err)
	}
	if missing != "" {
		return "", errors.New("checkout: files of the commit could not be written" + g.sourceHint(ctx, repo))
	}
	return sha, nil
}

// initShared creates the repository at wt on top of repo's object store.
func (g gitRunner) initShared(ctx context.Context, repo, wt string) error {
	format, err := g.output(ctx, repo, "rev-parse", "--show-object-format")
	if err != nil {
		return err
	}
	objects, err := g.gitPath(ctx, repo, "objects")
	if err != nil {
		return err
	}
	shallow, err := g.gitPath(ctx, repo, "shallow")
	if err != nil {
		return err
	}
	tags, err := g.output(ctx, repo, "for-each-ref", "--format=create %(refname) %(objectname)", "refs/tags")
	if err != nil {
		return err
	}
	if _, err := g.output(ctx, g.tmp, "init", "-q", "--template=", "--object-format="+format, wt); err != nil {
		return err
	}
	gitDir := filepath.Join(wt, ".git")
	if err := os.MkdirAll(filepath.Join(gitDir, "objects", "info"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(gitDir, "objects", "info", "alternates"), []byte(filepath.ToSlash(objects)+"\n"), 0o644); err != nil {
		return err
	}
	if err := copyFile(shallow, filepath.Join(gitDir, "shallow")); err != nil {
		return err
	}
	if tags == "" {
		return nil
	}
	_, err = g.run(ctx, gitCall{dir: wt, stdin: tags + "\n"}, "update-ref", "--stdin")
	return err
}

// gitPath is the absolute path of a file of repo's git dir (the common one
// for a linked worktree).
func (g gitRunner) gitPath(ctx context.Context, repo, name string) (string, error) {
	p, err := g.output(ctx, repo, "rev-parse", "--git-path", name)
	if err != nil {
		return "", err
	}
	if p = filepath.FromSlash(p); !filepath.IsAbs(p) {
		p = filepath.Join(repo, p)
	}
	return filepath.Abs(p)
}

// sourceHint explains a missing commit or file when repo is an incomplete clone.
func (g gitRunner) sourceHint(ctx context.Context, repo string) string {
	if out, _ := g.output(ctx, repo, "rev-parse", "--is-shallow-repository"); out == "true" {
		return " (the repository is a shallow clone; if the commit is older, run `git fetch --unshallow` there)"
	}
	if _, err := g.output(ctx, repo, "config", "--get-regexp", `^(extensions\.partialclone|remote\..*\.promisor)$`); err == nil {
		return " (the repository is a partial clone and lacks objects of this commit; use a full clone)"
	}
	return ""
}

// removeTemp deletes the run's temp dir. It reports whether the checkout wt is
// gone, and names the temp dir when something of it stayed. A read-only
// directory (a Go module cache, for one) is made writable, and a few retries
// cover a process that is still finishing.
func removeTemp(tmp, wt string) (gone bool, left string) {
	for i := 0; i < 5 && os.RemoveAll(tmp) != nil; i++ {
		_ = filepath.WalkDir(tmp, func(path string, d fs.DirEntry, _ error) error {
			if d == nil {
				return nil
			}
			if d.IsDir() {
				_ = os.Chmod(path, 0o700)
			} else if d.Type().IsRegular() {
				_ = os.Chmod(path, 0o600)
			}
			return nil
		})
		time.Sleep(time.Duration(i) * 50 * time.Millisecond)
	}
	_ = os.RemoveAll(tmp)
	if _, err := os.Lstat(tmp); !errors.Is(err, fs.ErrNotExist) {
		left = tmp
	}
	_, err := os.Lstat(wt)
	return errors.Is(err, fs.ErrNotExist), left
}
