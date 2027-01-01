package moduleenv

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"able/interpreter-go/pkg/driver"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func EnsureGitCheckout(baseDir, url string, spec *driver.DependencySpec) (string, string, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return "", "", err
	}

	constraint := ""
	if spec.Rev+spec.Tag+spec.Branch == "" {
		constraint = strings.TrimSpace(spec.Version)
	}
	var revision plumbing.Revision
	var descriptor string
	if constraint == "" {
		var err error
		if revision, descriptor, err = GitRevisionFromSpec(spec); err != nil {
			return "", "", err
		}
	}

	explicitRev := strings.TrimSpace(spec.Rev)
	if explicitRev != "" {
		existing := filepath.Join(baseDir, SanitizePathSegment(explicitRev))
		if _, err := os.Stat(existing); err == nil {
			return explicitRev, explicitRev, nil
		}
	}

	tmpDir, repo, err := cloneRepository(baseDir, url)
	if err != nil {
		return "", "", err
	}

	if constraint != "" {
		if descriptor, err = bestVersionTag(repo, constraint); err != nil {
			_ = os.RemoveAll(tmpDir)
			return "", "", fmt.Errorf("%s: %w", url, err)
		}
		revision = plumbing.Revision("refs/tags/" + descriptor)
	}

	hash, err := repo.ResolveRevision(revision)
	if branch, ok := strings.CutPrefix(string(revision), "refs/heads/"); ok && err != nil {
		// A clone has a branch of its own for the default one only.
		hash, err = repo.ResolveRevision(plumbing.Revision("refs/remotes/origin/" + branch))
		if err != nil {
			_ = os.RemoveAll(tmpDir)
			return "", "", fmt.Errorf("%s has no branch %s", url, branch)
		}
	}
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		if tag, ok := strings.CutPrefix(string(revision), "refs/tags/"); ok {
			return "", "", fmt.Errorf("%s has no tag %s", url, tag)
		}
		return "", "", fmt.Errorf("resolve revision %s: %w", revision, err)
	}

	version := GitPinnedVersion(descriptor, hash.String())
	targetDir := filepath.Join(baseDir, SanitizePathSegment(version))
	if _, err := os.Stat(targetDir); err == nil {
		_ = os.RemoveAll(tmpDir)
		return version, hash.String(), nil
	}

	if err := placeCheckout(repo, *hash, tmpDir, targetDir); err != nil {
		return "", "", err
	}
	return version, hash.String(), nil
}

// EnsureGitCommit puts the files of a locked commit in the directory of its
// version. Nothing is fetched when they are there.
func EnsureGitCommit(baseDir, url, version, commit string) error {
	targetDir := filepath.Join(baseDir, SanitizePathSegment(version))
	if _, err := os.Stat(targetDir); err == nil {
		return nil
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return err
	}
	tmpDir, repo, err := cloneRepository(baseDir, url)
	if err != nil {
		return err
	}
	hash, err := repo.ResolveRevision(plumbing.Revision(commit))
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("%s no longer has commit %s, which package.lock names (`able deps update` chooses another): %w", url, commit, err)
	}
	return placeCheckout(repo, *hash, tmpDir, targetDir)
}

// GitCacheName is the directory of a repository in the package cache. It
// follows from the URL, so projects that name the package differently share it.
func GitCacheName(url string) string {
	url = NormalizeGitURL(url)
	sum := sha256.Sum256([]byte(url))
	return fmt.Sprintf("%s-%x", SanitizePathSegment(strings.TrimSuffix(path.Base(filepath.ToSlash(url)), ".git")), sum[:4])
}

func cloneRepository(baseDir, url string) (string, *git.Repository, error) {
	tmpDir, err := os.MkdirTemp(baseDir, "git-fetch-*")
	if err != nil {
		return "", nil, err
	}
	repo, err := git.PlainClone(tmpDir, false, &git.CloneOptions{
		URL:               url,
		Depth:             0,
		RecurseSubmodules: git.DefaultSubmoduleRecursionDepth,
	})
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return "", nil, fmt.Errorf("git clone %s: %w", url, err)
	}
	return tmpDir, repo, nil
}

// placeCheckout moves the files of a commit, without the repository's history,
// from the clone in tmpDir to targetDir.
func placeCheckout(repo *git.Repository, hash plumbing.Hash, tmpDir, targetDir string) error {
	defer os.RemoveAll(tmpDir)
	worktree, err := repo.Worktree()
	if err != nil {
		return err
	}
	if err := worktree.Checkout(&git.CheckoutOptions{Hash: hash, Force: true}); err != nil {
		return fmt.Errorf("git checkout %s: %w", hash, err)
	}
	if err := os.RemoveAll(filepath.Join(tmpDir, ".git")); err != nil {
		return err
	}
	if err := os.Chmod(tmpDir, 0o755); err != nil {
		return err
	}
	if err := os.Rename(tmpDir, targetDir); err != nil {
		if _, exists := os.Stat(targetDir); exists != nil {
			return err
		}
	}
	return nil
}

// bestVersionTag picks the tag with the highest version that satisfies the
// constraint. A tag names a version with or without a leading v.
func bestVersionTag(repo *git.Repository, constraint string) (string, error) {
	refs, err := repo.Tags()
	if err != nil {
		return "", err
	}
	var tags []string
	if err := refs.ForEach(func(ref *plumbing.Reference) error {
		tags = append(tags, ref.Name().Short())
		return nil
	}); err != nil {
		return "", err
	}
	if best := driver.BestVersion(constraint, tags); best != "" {
		return best, nil
	}
	if len(tags) == 0 {
		return "", fmt.Errorf("no tag satisfies version %s; the repository has no tags", constraint)
	}
	return "", fmt.Errorf("no tag satisfies version %s (tags: %s)", constraint, strings.Join(tags, ", "))
}

func GitPinnedVersion(descriptor, commit string) string {
	commit = strings.TrimSpace(commit)
	descriptor = strings.TrimSpace(descriptor)
	if commit == "" {
		return descriptor
	}
	if descriptor == "" || descriptor == commit {
		return commit
	}
	return fmt.Sprintf("%s@%s", descriptor, commit)
}

func GitRevisionFromSpec(spec *driver.DependencySpec) (plumbing.Revision, string, error) {
	if rev := strings.TrimSpace(spec.Rev); rev != "" {
		return plumbing.Revision(rev), rev, nil
	}
	if tag := strings.TrimSpace(spec.Tag); tag != "" {
		return plumbing.Revision("refs/tags/" + tag), tag, nil
	}
	if branch := strings.TrimSpace(spec.Branch); branch != "" {
		return plumbing.Revision("refs/heads/" + branch), branch, nil
	}
	return "", "", fmt.Errorf("git dependencies require version, rev, tag, or branch")
}

func SanitizePathSegment(segment string) string {
	segment = strings.TrimSpace(segment)
	if segment == "" {
		return "head"
	}
	var b strings.Builder
	for _, r := range segment {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	result := b.String()
	if result == "" {
		return "head"
	}
	return result
}
