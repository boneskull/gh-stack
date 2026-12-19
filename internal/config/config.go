// internal/config/config.go
package config

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/boneskull/gh-stack/internal/git"
)

// ErrNotInitialized is returned when stack tracking is not initialized.
var ErrNotInitialized = errors.New("stack not initialized: run 'gh stack init' first")

// ErrBranchNotTracked is returned when a branch is not tracked.
var ErrBranchNotTracked = errors.New("branch not tracked")

// ErrNoPR is returned when a branch has no associated PR.
var ErrNoPR = errors.New("no PR associated with branch")

// ErrNoForkPoint is returned when a branch has no stored fork point.
var ErrNoForkPoint = errors.New("no fork point stored for branch")

// ErrNoPRBase is returned when a branch has no stored last-known PR base.
var ErrNoPRBase = errors.New("no PR base stored for branch")

// Config provides access to stack metadata stored in .git/config.
type Config struct {
	repoPath string
	gitPath  string
}

// Load creates a Config for the repository at the given path.
func Load(repoPath string) (*Config, error) {
	gitPath, err := git.ResolveGitPath()
	if err != nil {
		return nil, fmt.Errorf("failed to find git: %w", err)
	}
	if _, err := exec.Command(gitPath, "-C", repoPath, "rev-parse", "--git-dir").Output(); err != nil {
		return nil, errors.New("not a git repository")
	}
	return &Config{repoPath: repoPath, gitPath: gitPath}, nil
}

// GetTrunk returns the configured trunk branch name.
func (c *Config) GetTrunk() (string, error) {
	out, err := exec.Command(c.gitPath, "-C", c.repoPath, "config", "--get", "stack.trunk").Output()
	if err != nil {
		return "", ErrNotInitialized
	}
	return strings.TrimSpace(string(out)), nil
}

// SetTrunk sets the trunk branch name.
func (c *Config) SetTrunk(branch string) error {
	cmd := exec.Command(c.gitPath, "-C", c.repoPath, "config", "stack.trunk", branch)
	return cmd.Run()
}

// GetParent returns the parent branch for the given branch.
func (c *Config) GetParent(branch string) (string, error) {
	key := "branch." + branch + ".stackParent"
	out, err := exec.Command(c.gitPath, "-C", c.repoPath, "config", "--get", key).Output()
	if err != nil {
		return "", ErrBranchNotTracked
	}
	return strings.TrimSpace(string(out)), nil
}

// SetParent sets the parent branch for the given branch.
func (c *Config) SetParent(branch, parent string) error {
	key := "branch." + branch + ".stackParent"
	return exec.Command(c.gitPath, "-C", c.repoPath, "config", key, parent).Run()
}

// RemoveParent removes the parent tracking for a branch.
func (c *Config) RemoveParent(branch string) error {
	key := "branch." + branch + ".stackParent"
	// --unset returns error if key doesn't exist, which is fine
	_ = exec.Command(c.gitPath, "-C", c.repoPath, "config", "--unset", key).Run() //nolint:errcheck // unset returns error if key missing
	return nil
}

// GetPR returns the PR number for the given branch.
func (c *Config) GetPR(branch string) (int, error) {
	key := "branch." + branch + ".stackPR"
	out, err := exec.Command(c.gitPath, "-C", c.repoPath, "config", "--get", key).Output()
	if err != nil {
		return 0, ErrNoPR
	}
	return strconv.Atoi(strings.TrimSpace(string(out)))
}

// SetPR sets the PR number for the given branch.
func (c *Config) SetPR(branch string, pr int) error {
	key := "branch." + branch + ".stackPR"
	return exec.Command(c.gitPath, "-C", c.repoPath, "config", key, strconv.Itoa(pr)).Run()
}

// RemovePR removes the PR association for a branch.
func (c *Config) RemovePR(branch string) error {
	key := "branch." + branch + ".stackPR"
	// --unset returns error if key doesn't exist, which is fine
	_ = exec.Command(c.gitPath, "-C", c.repoPath, "config", "--unset", key).Run() //nolint:errcheck // unset returns error if key missing
	return nil
}

// GetForkPoint returns the stored fork point SHA for a branch.
// The fork point is where the branch originally diverged from its parent.
func (c *Config) GetForkPoint(branch string) (string, error) {
	key := "branch." + branch + ".stackForkPoint"
	out, err := exec.Command(c.gitPath, "-C", c.repoPath, "config", "--get", key).Output()
	if err != nil {
		return "", ErrNoForkPoint
	}
	return strings.TrimSpace(string(out)), nil
}

// SetForkPoint stores the fork point SHA for a branch.
func (c *Config) SetForkPoint(branch, sha string) error {
	key := "branch." + branch + ".stackForkPoint"
	return exec.Command(c.gitPath, "-C", c.repoPath, "config", key, sha).Run()
}

// RemoveForkPoint removes the stored fork point for a branch.
func (c *Config) RemoveForkPoint(branch string) error {
	key := "branch." + branch + ".stackForkPoint"
	_ = exec.Command(c.gitPath, "-C", c.repoPath, "config", "--unset", key).Run() //nolint:errcheck // unset returns error if key missing
	return nil
}

// GetPRBase returns the last-known remote PR base branch for the given branch.
// This is used to detect when a PR's base transitions to trunk so the publish
// prompt fires only on that transition rather than on every submit run.
func (c *Config) GetPRBase(branch string) (string, error) {
	key := "branch." + branch + ".stackPRBase"
	out, err := exec.Command(c.gitPath, "-C", c.repoPath, "config", "--get", key).Output()
	if err != nil {
		return "", ErrNoPRBase
	}
	return strings.TrimSpace(string(out)), nil
}

// SetPRBase stores the last-known remote PR base branch for the given branch.
func (c *Config) SetPRBase(branch, base string) error {
	key := "branch." + branch + ".stackPRBase"
	return exec.Command(c.gitPath, "-C", c.repoPath, "config", key, base).Run()
}

// RemovePRBase removes the stored PR base for a branch.
func (c *Config) RemovePRBase(branch string) error {
	key := "branch." + branch + ".stackPRBase"
	_ = exec.Command(c.gitPath, "-C", c.repoPath, "config", "--unset", key).Run() //nolint:errcheck // unset returns error if key missing
	return nil
}

// ListTrackedBranches returns all branches that have a stackParent set.
func (c *Config) ListTrackedBranches() ([]string, error) {
	// Note: git normalizes config keys to lowercase, so stackParent becomes stackparent
	out, err := exec.Command(c.gitPath, "-C", c.repoPath, "config", "--get-regexp", "^branch\\..*\\.stackparent$").Output()
	if err != nil {
		// No matches is not an error — git config exits non-zero when no keys match
		return []string{}, nil //nolint:nilerr // non-zero exit = no matching config keys
	}

	var branches []string
	re := regexp.MustCompile(`^branch\.(.+)\.stackparent\s+`)
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if matches := re.FindStringSubmatch(line); len(matches) > 1 {
			branches = append(branches, matches[1])
		}
	}
	return branches, nil
}
