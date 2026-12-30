// cmd/submit_internal_test.go
//
// This file uses package cmd (not cmd_test) to unit-test unexported helpers
// like unwrapParagraphs, isBlockElement, etc. that are pure functions with no
// dependency on command wiring. The external test files (package cmd_test)
// cover command-level integration behavior.
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/boneskull/gh-stack/internal/config"
	"github.com/boneskull/gh-stack/internal/git"
	"github.com/boneskull/gh-stack/internal/github"
	"github.com/boneskull/gh-stack/internal/state"
	"github.com/boneskull/gh-stack/internal/style"
	"github.com/boneskull/gh-stack/internal/tree"
	"github.com/boneskull/gh-stack/internal/undo"
)

func TestUnwrapParagraphs(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "empty string",
			in:   "",
			want: "",
		},
		{
			name: "single line",
			in:   "Hello world",
			want: "Hello world",
		},
		{
			name: "hard-wrapped paragraph becomes single line",
			in:   "This is a paragraph that was\nhard-wrapped at around 72 columns\nfor the commit message.",
			want: "This is a paragraph that was hard-wrapped at around 72 columns for the commit message.",
		},
		{
			name: "blank lines preserved as paragraph breaks",
			in:   "First paragraph that is\nhard-wrapped.\n\nSecond paragraph also\nhard-wrapped.",
			want: "First paragraph that is hard-wrapped.\n\nSecond paragraph also hard-wrapped.",
		},
		{
			name: "fenced code block preserved verbatim",
			in:   "Before code:\n\n```go\nfunc main() {\n    fmt.Println(\"hello\")\n}\n```\n\nAfter code.",
			want: "Before code:\n\n```go\nfunc main() {\n    fmt.Println(\"hello\")\n}\n```\n\nAfter code.",
		},
		{
			name: "tilde fenced code block preserved",
			in:   "Text before.\n\n~~~\ncode here\n~~~\n\nText after.",
			want: "Text before.\n\n~~~\ncode here\n~~~\n\nText after.",
		},
		{
			name: "indented code block preserved",
			in:   "Some text.\n\n    indented code line 1\n    indented code line 2\n\nMore text.",
			want: "Some text.\n\n    indented code line 1\n    indented code line 2\n\nMore text.",
		},
		{
			name: "list continuation with indent is joined",
			in:   "Changes:\n\n- First item\n- Second item that is\n  also long\n- Third item",
			want: "Changes:\n\n- First item\n- Second item that is also long\n- Third item",
		},
		{
			name: "list continuation without indent is joined",
			in:   "Changes:\n\n- First item\n- Second item that is\nhard-wrapped here\n- Third item",
			want: "Changes:\n\n- First item\n- Second item that is hard-wrapped here\n- Third item",
		},
		{
			name: "ordered list items preserved",
			in:   "Steps:\n\n1. First step\n2. Second step\n3. Third step",
			want: "Steps:\n\n1. First step\n2. Second step\n3. Third step",
		},
		{
			name: "hard-wrapped ordered list item is joined",
			in:   "Steps:\n\n1. First step that is\nhard-wrapped here\n2. Second step",
			want: "Steps:\n\n1. First step that is hard-wrapped here\n2. Second step",
		},
		{
			name: "nested list items preserved",
			in:   "- Item 1\n  - Nested item\n  - Another nested\n- Item 2",
			want: "- Item 1\n  - Nested item\n  - Another nested\n- Item 2",
		},
		{
			name: "hard-wrapped nested list item is joined",
			in:   "- Item 1\n  - Nested item that is\n    also long\n- Item 2",
			want: "- Item 1\n  - Nested item that is also long\n- Item 2",
		},
		{
			name: "headers preserved",
			in:   "## Section\n\nParagraph that is\nhard-wrapped here.\n\n### Subsection\n\nAnother para.",
			want: "## Section\n\nParagraph that is hard-wrapped here.\n\n### Subsection\n\nAnother para.",
		},
		{
			name: "blockquotes preserved",
			in:   "> This is a quote\n> that spans lines\n\nRegular text.",
			want: "> This is a quote\n> that spans lines\n\nRegular text.",
		},
		{
			name: "horizontal rule preserved",
			in:   "Above\n\n---\n\nBelow",
			want: "Above\n\n---\n\nBelow",
		},
		{
			name: "realistic commit message body",
			in:   "This commit refactors the authentication middleware to\nuse JWT tokens instead of session cookies. The change\nimproves scalability by removing server-side session\nstorage requirements.\n\nKey changes:\n\n- Replace session middleware with JWT validation\n- Add token refresh endpoint\n- Update tests to use new auth flow\n\nBreaking change: clients must now send an\n`Authorization: Bearer <token>` header instead of\nrelying on cookies.",
			want: "This commit refactors the authentication middleware to use JWT tokens instead of session cookies. The change improves scalability by removing server-side session storage requirements.\n\nKey changes:\n\n- Replace session middleware with JWT validation\n- Add token refresh endpoint\n- Update tests to use new auth flow\n\nBreaking change: clients must now send an `Authorization: Bearer <token>` header instead of relying on cookies.",
		},
		{
			name: "pipe tables preserved",
			in:   "Results:\n\n| Name | Value |\n|------|-------|\n| foo  | 42    |",
			want: "Results:\n\n| Name | Value |\n|------|-------|\n| foo  | 42    |",
		},
		{
			name: "trailing whitespace on wrapped lines is trimmed",
			in:   "Line one with trailing space   \nline two.",
			want: "Line one with trailing space line two.",
		},
		{
			name: "HTML tags cause bail-out",
			in:   "Some text that is\nhard-wrapped.\n\n<details>\n<summary>Click me</summary>\nHidden content\n</details>",
			want: "Some text that is\nhard-wrapped.\n\n<details>\n<summary>Click me</summary>\nHidden content\n</details>",
		},
		{
			name: "inline HTML tag causes bail-out",
			in:   "This has a <br/> in it\nand wraps.",
			want: "This has a <br/> in it\nand wraps.",
		},
		{
			name: "angle bracket in non-HTML context still unwraps",
			in:   "The value x < y is\nalways true.",
			want: "The value x < y is always true.",
		},
		{
			name: "HTML inside fenced code block does not trigger bail-out",
			in:   "This adds a component.\n\n```html\n<div class=\"wrapper\">\n  <span>hello</span>\n</div>\n```\n\nThe paragraph is\nhard-wrapped here.",
			want: "This adds a component.\n\n```html\n<div class=\"wrapper\">\n  <span>hello</span>\n</div>\n```\n\nThe paragraph is hard-wrapped here.",
		},
		{
			name: "HTML inside indented code block does not trigger bail-out",
			in:   "Example:\n\n    <div>indented html</div>\n\nMore text that is\nhard-wrapped.",
			want: "Example:\n\n    <div>indented html</div>\n\nMore text that is hard-wrapped.",
		},
		{
			name: "HTML in prose with code block HTML still bails out",
			in:   "Use the <details> tag.\n\n```html\n<div>code</div>\n```",
			want: "Use the <details> tag.\n\n```html\n<div>code</div>\n```",
		},
		{
			name: "mismatched fence markers do not close each other",
			in:   "Text before.\n\n```\n~~~\nstill in code\n```\n\nParagraph that is\nhard-wrapped.",
			want: "Text before.\n\n```\n~~~\nstill in code\n```\n\nParagraph that is hard-wrapped.",
		},
		{
			name: "tilde fence with backticks inside",
			in:   "Text.\n\n~~~\n```\nnested marker\n~~~\n\nWrapped line\ncontinues here.",
			want: "Text.\n\n~~~\n```\nnested marker\n~~~\n\nWrapped line continues here.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unwrapParagraphs(tt.in)
			if got != tt.want {
				t.Errorf("unwrapParagraphs() mismatch\n got: %q\nwant: %q", got, tt.want)
			}
		})
	}
}

func TestContainsHTMLOutsideCode(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"no HTML", "just plain text", false},
		{"HTML in prose", "Use <div> here", true},
		{"HTML in fenced code block", "```\n<div>hi</div>\n```", false},
		{"HTML in indented code block", "    <div>hi</div>", false},
		{"HTML in inline code", "Use `<div>` for this", false},
		{"HTML in prose AND code block", "<br/>\n\n```\n<div>x</div>\n```", true},
		{"angle bracket not HTML", "x < y", false},
		{"hyphenated custom element", "Use <my-component> here", true},
		{"namespaced XML tag", "The <xml:tag> element", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := containsHTMLOutsideCode(tt.in)
			if got != tt.want {
				t.Errorf("containsHTMLOutsideCode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsListItem(t *testing.T) {
	listLines := []string{
		"- item",
		"* item",
		"+ item",
		"-",
		"*",
		"+",
		"1. ordered",
		"12. multi-digit",
		"  - indented unordered",
		"  * indented star",
		"  1. indented ordered",
		"\t- tab indented",
	}
	for _, line := range listLines {
		if !isListItem(line) {
			t.Errorf("expected isListItem(%q) = true", line)
		}
	}

	nonListLines := []string{
		"just text",
		"# Header",
		"> blockquote",
		"| table",
		"2nd place finish",
		"",
	}
	for _, line := range nonListLines {
		if isListItem(line) {
			t.Errorf("expected isListItem(%q) = false", line)
		}
	}
}

func TestIsBlockElement(t *testing.T) {
	blockLines := []string{
		"# Header",
		"## Header 2",
		"- list item",
		"* list item",
		"+ list item",
		"1. ordered",
		"12. multi-digit ordered",
		"> blockquote",
		"| table row",
	}
	for _, line := range blockLines {
		if !isBlockElement(line) {
			t.Errorf("expected isBlockElement(%q) = true", line)
		}
	}

	nonBlockLines := []string{
		"just text",
		"This starts a sentence.",
		"2nd place finish",
	}
	for _, line := range nonBlockLines {
		if isBlockElement(line) {
			t.Errorf("expected isBlockElement(%q) = false", line)
		}
	}
}

func TestIsHorizontalRule(t *testing.T) {
	rules := []string{"---", "***", "___", "- - -", "* * *", "----", "****"}
	for _, r := range rules {
		if !isHorizontalRule(r) {
			t.Errorf("expected isHorizontalRule(%q) = true", r)
		}
	}

	nonRules := []string{"--", "**", "-", "abc", "---x"}
	for _, r := range nonRules {
		if isHorizontalRule(r) {
			t.Errorf("expected isHorizontalRule(%q) = false", r)
		}
	}
}

func TestIsBaseBranchInvalidError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
		{
			name: "unrelated error",
			err:  errors.New("network timeout"),
			want: false,
		},
		{
			name: "exact GitHub 422 error",
			err:  errors.New("failed to create PR: HTTP 422: Validation Failed (https://api.github.com/repos/owner/repo/pulls)\nPullRequest.base is invalid"),
			want: true,
		},
		{
			name: "short form",
			err:  errors.New("base is invalid"),
			want: true,
		},
		{
			name: "wrapped error",
			err:  fmt.Errorf("something went wrong: %w", errors.New("PullRequest.base is invalid")),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isBaseBranchInvalidError(tt.err)
			if got != tt.want {
				t.Errorf("isBaseBranchInvalidError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func setupTestRepo(t *testing.T) *config.Config {
	t.Helper()
	dir := t.TempDir()
	if err := exec.Command("git", "init", dir).Run(); err != nil {
		t.Fatalf("git init failed: %v", err)
	}
	exec.Command("git", "-C", dir, "config", "user.email", "test@test.com").Run() //nolint:errcheck
	exec.Command("git", "-C", dir, "config", "user.name", "Test").Run()           //nolint:errcheck
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load failed: %v", err)
	}
	return cfg
}

// setupTestRepoWithDir is like setupTestRepo but also returns the directory path
// for callers that need to run git commands directly or construct a git.Git instance.
func setupTestRepoWithDir(t *testing.T) (*config.Config, string) {
	t.Helper()
	dir := t.TempDir()
	if err := exec.Command("git", "init", dir).Run(); err != nil {
		t.Fatalf("git init failed: %v", err)
	}
	exec.Command("git", "-C", dir, "config", "user.email", "test@test.com").Run() //nolint:errcheck
	exec.Command("git", "-C", dir, "config", "user.name", "Test").Run()           //nolint:errcheck
	// Create an initial commit so the repo has a HEAD and we can create branches.
	exec.Command("git", "-C", dir, "commit", "--allow-empty", "-m", "init").Run() //nolint:errcheck
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load failed: %v", err)
	}
	return cfg, dir
}

func TestIsTransitionToTrunk(t *testing.T) {
	trunk := "main"

	t.Run("no_stored_base_returns_true", func(t *testing.T) {
		cfg := setupTestRepo(t)
		// No stored base — first run after PR creation; should prompt.
		if !isTransitionToTrunk(cfg, "feat-a", trunk) {
			t.Error("expected true when no stored base exists")
		}
	})

	t.Run("stored_base_is_not_trunk_returns_true", func(t *testing.T) {
		cfg := setupTestRepo(t)
		// Branch previously targeted a non-trunk parent; now it targets trunk.
		if err := cfg.SetPRBase("feat-a", "feat-parent"); err != nil {
			t.Fatalf("SetPRBase failed: %v", err)
		}
		if !isTransitionToTrunk(cfg, "feat-a", trunk) {
			t.Error("expected true when stored base is not trunk")
		}
	})

	t.Run("stored_base_is_trunk_returns_false", func(t *testing.T) {
		cfg := setupTestRepo(t)
		// Branch was already targeting trunk on the previous run; don't re-prompt.
		if err := cfg.SetPRBase("feat-a", trunk); err != nil {
			t.Fatalf("SetPRBase failed: %v", err)
		}
		if isTransitionToTrunk(cfg, "feat-a", trunk) {
			t.Error("expected false when stored base is already trunk")
		}
	})

	t.Run("different_branches_are_independent", func(t *testing.T) {
		cfg := setupTestRepo(t)
		// feat-a already targeting trunk; feat-b has no stored base.
		if err := cfg.SetPRBase("feat-a", trunk); err != nil {
			t.Fatalf("SetPRBase failed: %v", err)
		}
		if isTransitionToTrunk(cfg, "feat-a", trunk) {
			t.Error("feat-a: expected false when stored base is trunk")
		}
		if !isTransitionToTrunk(cfg, "feat-b", trunk) {
			t.Error("feat-b: expected true when no stored base exists")
		}
	})

	t.Run("custom_trunk_name_works", func(t *testing.T) {
		cfg := setupTestRepo(t)
		customTrunk := "master"
		// Stored as "master"; should not prompt.
		if err := cfg.SetPRBase("feat-a", customTrunk); err != nil {
			t.Fatalf("SetPRBase failed: %v", err)
		}
		if isTransitionToTrunk(cfg, "feat-a", customTrunk) {
			t.Error("expected false with custom trunk name already stored")
		}
		// Stored as something else; should prompt.
		if err := cfg.SetPRBase("feat-b", "other-branch"); err != nil {
			t.Fatalf("SetPRBase failed: %v", err)
		}
		if !isTransitionToTrunk(cfg, "feat-b", customTrunk) {
			t.Error("expected true when stored base is not the custom trunk")
		}
	})
}

// TestIsTransitionToTrunkOrderingInvariant verifies the property that
// isTransitionToTrunk must be evaluated BEFORE SetPRBase is called with trunk,
// because SetPRBase overwrites the stored value that the function reads.
// This guards against the regression where SetPRBase was called before
// maybeMarkPRReady in the prActionUpdate path, silently suppressing the prompt.
func TestIsTransitionToTrunkOrderingInvariant(t *testing.T) {
	trunk := "main"

	t.Run("returns_true_before_SetPRBase_when_parent_stored", func(t *testing.T) {
		cfg := setupTestRepo(t)
		if err := cfg.SetPRBase("feat-a", "feat-parent"); err != nil {
			t.Fatalf("SetPRBase failed: %v", err)
		}
		// Simulates the correct ordering: check transition BEFORE persisting trunk.
		transitionDetected := isTransitionToTrunk(cfg, "feat-a", trunk)
		_ = cfg.SetPRBase("feat-a", trunk)
		if !transitionDetected {
			t.Error("expected transition to be detected when checked before SetPRBase(trunk)")
		}
	})

	t.Run("returns_false_after_SetPRBase_wrong_order", func(t *testing.T) {
		cfg := setupTestRepo(t)
		if err := cfg.SetPRBase("feat-a", "feat-parent"); err != nil {
			t.Fatalf("SetPRBase failed: %v", err)
		}
		// Simulates the buggy ordering: persist trunk BEFORE checking transition.
		_ = cfg.SetPRBase("feat-a", trunk)
		transitionDetected := isTransitionToTrunk(cfg, "feat-a", trunk)
		if transitionDetected {
			t.Error("demonstrates the bug: SetPRBase before check suppresses the prompt")
		}
	})
}

func TestApplyMustPushForSkippedAncestors(t *testing.T) {
	main := &tree.Node{Name: "main"}
	featA := &tree.Node{Name: "feat-a", Parent: main}
	featB := &tree.Node{Name: "feat-b", Parent: featA}

	t.Run("skipped_parent_pushed_when_child_gets_PR", func(t *testing.T) {
		decisions := []*prDecision{
			{node: featA, action: prActionSkip, skipReason: "user"},
			{node: featB, action: prActionCreate, title: "t", body: "b", draft: false},
		}
		applyMustPushForSkippedAncestors(decisions)
		if !decisions[0].pushAnyway {
			t.Error("feat-a should be marked pushAnyway when feat-b gets a PR")
		}
	})

	t.Run("skipped_branch_not_marked_when_no_descendant_PR", func(t *testing.T) {
		decisions := []*prDecision{
			{node: featA, action: prActionSkip, skipReason: "user"},
			{node: featB, action: prActionSkip, skipReason: "user"},
		}
		applyMustPushForSkippedAncestors(decisions)
		if decisions[0].pushAnyway || decisions[1].pushAnyway {
			t.Error("no pushAnyway when entire subtree is skipped")
		}
	})

	t.Run("skipped_parent_when_child_updates_PR", func(t *testing.T) {
		decisions := []*prDecision{
			{node: featA, action: prActionSkip, skipReason: "user"},
			{node: featB, action: prActionUpdate, prNum: 42},
		}
		applyMustPushForSkippedAncestors(decisions)
		if !decisions[0].pushAnyway {
			t.Error("feat-a should be pushAnyway when feat-b updates a PR")
		}
	})

	t.Run("skipped_parent_when_child_adopts_PR", func(t *testing.T) {
		decisions := []*prDecision{
			{node: featA, action: prActionSkip, skipReason: "user"},
			{node: featB, action: prActionAdopt, adoptPR: &github.PR{Number: 7}},
		}
		applyMustPushForSkippedAncestors(decisions)
		if !decisions[0].pushAnyway {
			t.Error("feat-a should be pushAnyway when feat-b adopts a PR")
		}
	})

	t.Run("three_level_chain_both_skipped_ancestors", func(t *testing.T) {
		featC := &tree.Node{Name: "feat-c", Parent: featB}
		decisions := []*prDecision{
			{node: featA, action: prActionSkip, skipReason: "user"},
			{node: featB, action: prActionSkip, skipReason: "user"},
			{node: featC, action: prActionCreate, title: "t", body: "b", draft: false},
		}
		applyMustPushForSkippedAncestors(decisions)
		if !decisions[0].pushAnyway || !decisions[1].pushAnyway {
			t.Errorf("both ancestors should be pushAnyway, got feat-a=%v feat-b=%v", decisions[0].pushAnyway, decisions[1].pushAnyway)
		}
	})

	t.Run("non_skipped_ancestor_not_given_pushAnyway_flag", func(t *testing.T) {
		decisions := []*prDecision{
			{node: featA, action: prActionUpdate, prNum: 1},
			{node: featB, action: prActionCreate, title: "t", body: "b", draft: false},
		}
		applyMustPushForSkippedAncestors(decisions)
		if decisions[0].pushAnyway {
			t.Error("feat-a is not skipped; pushAnyway should stay false")
		}
	})
}

func TestCollectSubmitPRURL(t *testing.T) {
	ghClient := github.NewClientWithREST(nil, "owner", "repo")

	type prResult struct {
		action  prAction
		prNum   int
		adopted bool
		err     error
	}

	tests := []struct {
		name    string
		opts    SubmitOptions
		results []prResult
		want    []string
	}{
		{
			name: "all branches create new PRs",
			opts: SubmitOptions{OpenWeb: true},
			results: []prResult{
				{action: prActionCreate, prNum: 10},
				{action: prActionCreate, prNum: 11},
			},
			want: []string{
				"https://github.com/owner/repo/pull/10",
				"https://github.com/owner/repo/pull/11",
			},
		},
		{
			name: "all PRs already exist and are updated",
			opts: SubmitOptions{OpenWeb: true},
			results: []prResult{
				{action: prActionUpdate, prNum: 20},
				{action: prActionUpdate, prNum: 21},
			},
		},
		{
			name: "mixed created updated and adopted PRs",
			opts: SubmitOptions{OpenWeb: true},
			results: []prResult{
				{action: prActionUpdate, prNum: 30},
				{action: prActionCreate, prNum: 31},
				{action: prActionAdopt, prNum: 32, adopted: true},
				{action: prActionCreate, prNum: 33, adopted: true},
				{action: prActionCreate, prNum: 34},
			},
			want: []string{
				"https://github.com/owner/repo/pull/31",
				"https://github.com/owner/repo/pull/34",
			},
		},
		{
			name: "create failure contributes no URL and later creates still open",
			opts: SubmitOptions{OpenWeb: true},
			results: []prResult{
				{action: prActionCreate, prNum: 40, err: errors.New("create failed")},
				{action: prActionCreate, prNum: 41},
			},
			want: []string{"https://github.com/owner/repo/pull/41"},
		},
		{
			name: "web disabled collects no URLs",
			opts: SubmitOptions{},
			results: []prResult{
				{action: prActionCreate, prNum: 50},
			},
		},
		{
			name: "dry run collects no URLs",
			opts: SubmitOptions{DryRun: true, OpenWeb: true},
			results: []prResult{
				{action: prActionCreate, prNum: 60},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, result := range tt.results {
				got = collectSubmitPRURL(got, tt.opts, result.action, result.prNum, result.adopted, result.err, ghClient)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("collectSubmitPRURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRunSubmitRejectsSkipPRsWithWeb(t *testing.T) {
	oldDryRun := submitDryRunFlag
	oldCurrentOnly := submitCurrentOnlyFlag
	oldUpdateOnly := submitUpdateOnlyFlag
	oldPushOnly := submitPushOnlyFlag
	oldYes := submitYesFlag
	oldWeb := submitWebFlag
	oldFrom := submitFromFlag
	oldNoUpdateRefs := submitNoUpdateRefsFlag
	t.Cleanup(func() {
		submitDryRunFlag = oldDryRun
		submitCurrentOnlyFlag = oldCurrentOnly
		submitUpdateOnlyFlag = oldUpdateOnly
		submitPushOnlyFlag = oldPushOnly
		submitYesFlag = oldYes
		submitWebFlag = oldWeb
		submitFromFlag = oldFrom
		submitNoUpdateRefsFlag = oldNoUpdateRefs
	})

	submitDryRunFlag = false
	submitCurrentOnlyFlag = false
	submitUpdateOnlyFlag = false
	submitPushOnlyFlag = true
	submitYesFlag = false
	submitWebFlag = true
	submitFromFlag = ""
	submitNoUpdateRefsFlag = false

	err := runSubmit(nil, nil)
	if err == nil {
		t.Fatal("expected --skip-prs/--web validation error")
	}
	if !strings.Contains(err.Error(), "--skip-prs and --web cannot be used together") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteMergedBranchClearsPRBase(t *testing.T) {
	cfg, dir := setupTestRepoWithDir(t)
	g := git.New(dir)
	s := style.New()

	trunk, err := g.CurrentBranch()
	if err != nil {
		t.Fatalf("CurrentBranch failed: %v", err)
	}
	if err := cfg.SetTrunk(trunk); err != nil {
		t.Fatalf("SetTrunk failed: %v", err)
	}

	// Create feature-a with a commit so git can delete it later.
	if err := exec.Command("git", "-C", dir, "checkout", "-b", "feature-a").Run(); err != nil {
		t.Fatalf("create branch failed: %v", err)
	}
	if err := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-m", "feat").Run(); err != nil {
		t.Fatalf("commit failed: %v", err)
	}
	if err := exec.Command("git", "-C", dir, "checkout", trunk).Run(); err != nil {
		t.Fatalf("checkout trunk failed: %v", err)
	}

	if err := cfg.SetParent("feature-a", trunk); err != nil {
		t.Fatalf("SetParent failed: %v", err)
	}
	if err := cfg.SetPR("feature-a", 10); err != nil {
		t.Fatalf("SetPR failed: %v", err)
	}
	if err := cfg.SetPRBase("feature-a", trunk); err != nil {
		t.Fatalf("SetPRBase failed: %v", err)
	}

	currentBranch := trunk
	deleteMergedBranch(g, cfg, "feature-a", trunk, &currentBranch, s)

	if v, err := cfg.GetPRBase("feature-a"); err == nil {
		t.Errorf("expected stackPRBase to be removed after deleteMergedBranch, got %q", v)
	}
	if v, err := cfg.GetPR("feature-a"); err == nil {
		t.Errorf("expected stackPR to be removed after deleteMergedBranch, got %d", v)
	}
}

func TestOrphanMergedBranchClearsPRBase(t *testing.T) {
	cfg, dir := setupTestRepoWithDir(t)
	g := git.New(dir)
	s := style.New()

	trunk, err := g.CurrentBranch()
	if err != nil {
		t.Fatalf("CurrentBranch failed: %v", err)
	}
	if err := cfg.SetTrunk(trunk); err != nil {
		t.Fatalf("SetTrunk failed: %v", err)
	}

	if err := cfg.SetParent("feature-a", trunk); err != nil {
		t.Fatalf("SetParent failed: %v", err)
	}
	if err := cfg.SetPR("feature-a", 11); err != nil {
		t.Fatalf("SetPR failed: %v", err)
	}
	if err := cfg.SetPRBase("feature-a", trunk); err != nil {
		t.Fatalf("SetPRBase failed: %v", err)
	}

	orphanMergedBranch(cfg, "feature-a", s)

	if v, err := cfg.GetPRBase("feature-a"); err == nil {
		t.Errorf("expected stackPRBase to be removed after orphanMergedBranch, got %q", v)
	}
	if v, err := cfg.GetPR("feature-a"); err == nil {
		t.Errorf("expected stackPR to be removed after orphanMergedBranch, got %d", v)
	}
	if v, err := cfg.GetParent("feature-a"); err == nil {
		t.Errorf("expected stackParent to be removed after orphanMergedBranch, got %q", v)
	}
}

func setupSubmitStack(t *testing.T) (*config.Config, *git.Git, *tree.Node) {
	t.Helper()
	cfg, dir := setupTestRepoWithDir(t)
	g := git.New(dir)
	trunk, branchErr := g.CurrentBranch()
	if branchErr != nil {
		t.Fatal(branchErr)
	}
	if err := cfg.SetTrunk(trunk); err != nil {
		t.Fatal(err)
	}
	for i, branch := range []struct{ name, parent string }{
		{"base", trunk},
		{"middle", "base"},
		{"child-a", "middle"},
		{"grandchild", "child-a"},
		{"child-b", "middle"},
		{"sibling", "base"},
	} {
		if err := errors.Join(
			g.CreateBranchAt(branch.name, "HEAD"),
			cfg.SetParent(branch.name, branch.parent),
			cfg.SetPR(branch.name, i+1),
			cfg.SetForkPoint(branch.name, "fork"),
			cfg.SetPRBase(branch.name, branch.parent),
		); err != nil {
			t.Fatal(err)
		}
	}
	root, err := tree.Build(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return cfg, g, root
}

func assertSubmitOrphaned(t *testing.T, cfg *config.Config, g *git.Git, names ...string) {
	t.Helper()
	for _, name := range names {
		_, parentErr := cfg.GetParent(name)
		_, prErr := cfg.GetPR(name)
		_, forkErr := cfg.GetForkPoint(name)
		_, baseErr := cfg.GetPRBase(name)
		if !errors.Is(parentErr, config.ErrBranchNotTracked) || !errors.Is(prErr, config.ErrNoPR) ||
			!errors.Is(forkErr, config.ErrNoForkPoint) || !errors.Is(baseErr, config.ErrNoPRBase) {
			t.Errorf("%s still has stack metadata", name)
		}
		if !g.BranchExists(name) {
			t.Errorf("missing Git branch %s", name)
		}
	}
}

func TestSubmitOrphanSubtree(t *testing.T) {
	for _, tt := range []struct {
		name         string
		current, yes bool
		opts         SubmitOptions
	}{
		{name: "update", opts: SubmitOptions{UpdateOnly: true}},
		{name: "current", current: true},
		{name: "yes", yes: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, g, root := setupSubmitStack(t)
			s := style.NewWithColor(false)
			branches := tree.GetDescendants(root)
			base, sibling := tree.FindNode(root, "base"), tree.FindNode(root, "sibling")
			wantBranches := []*tree.Node{base, sibling}
			wantLookups := []int{1, 2, 6}
			if tt.current {
				branches = []*tree.Node{tree.FindNode(root, "middle")}
				wantBranches = nil
				wantLookups = []int{2}
			}
			var lookups []int
			checkCleanup := func() {
				t.Helper()
				assertSubmitOrphaned(t, cfg, g, "middle", "child-a", "grandchild", "child-b")
			}
			getPR := func(number int) (*github.PR, error) {
				lookups = append(lookups, number)
				switch number {
				case 2:
					return &github.PR{State: "closed"}, nil
				case 6:
					checkCleanup() // Must happen before processing the sibling.
				}
				return &github.PR{State: "open"}, nil
			}
			var prompts []string
			confirm := func(question string, defaultValue bool) (bool, error) {
				if defaultValue {
					t.Error("expected default no")
				}
				prompts = append(prompts, question)
				return true, nil
			}
			kept, closed, err := checkSubmitPRs(cfg, branches, tt.yes, true, getPR, confirm, s)
			if err != nil {
				t.Fatal(err)
			}
			wantPrompts := []string{"PR #2 for middle is closed. Stop tracking middle, child-a, grandchild, child-b?"}
			if tt.yes {
				wantPrompts = nil
			}
			if !slices.Equal(prompts, wantPrompts) || !slices.Equal(lookups, wantLookups) {
				t.Errorf("prompts %q, lookups %v, want %q, %v", prompts, lookups, wantPrompts, wantLookups)
			}
			if tt.current {
				checkCleanup()
			}
			if !slices.Equal(tree.GetDescendants(root), []*tree.Node{base, sibling}) {
				t.Errorf("unexpected stack comment tree:\n%s", tree.FormatTree(root, tree.FormatOptions{}))
			}
			if !slices.Equal(kept, wantBranches) {
				t.Fatalf("unexpected push candidates: %v", kept)
			}
			decisions := planPRDecisions(g, cfg, nil, root.Name, kept, tt.opts, closed, s)
			if len(decisions) != len(wantBranches) {
				t.Fatalf("got %d PR decisions, want %d", len(decisions), len(wantBranches))
			}
			for i, d := range decisions {
				if d.node != wantBranches[i] || d.action != prActionUpdate || d.prNum != wantBranches[i].PR {
					t.Errorf("unexpected PR decision: %+v", d)
				}
			}
		})
	}
}

func TestSubmitOrphanMergedLeaf(t *testing.T) {
	cfg, g, root := setupSubmitStack(t)
	leaf := tree.FindNode(root, "sibling")
	getPR := func(int) (*github.PR, error) { return &github.PR{Merged: true}, nil }
	var prompts []string
	confirm := func(question string, _ bool) (bool, error) {
		prompts = append(prompts, question)
		return true, nil
	}
	kept, _, err := checkSubmitPRs(cfg, []*tree.Node{leaf}, false, true, getPR, confirm, style.NewWithColor(false))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(prompts, []string{"PR #6 for sibling is merged. Stop tracking sibling?"}) || len(kept) != 0 {
		t.Fatalf("prompts %q, kept %v", prompts, kept)
	}
	assertSubmitOrphaned(t, cfg, g, "sibling")
}

func TestSubmitKeepTrackedPR(t *testing.T) {
	promptErr := errors.New("prompt interrupted")
	for _, tt := range []struct {
		name                  string
		interactive           bool
		lookupErr, confirmErr error
		wantPrompts           int
	}{
		{name: "decline", interactive: true, wantPrompts: 1},
		{name: "noninteractive"},
		{name: "lookup failure", interactive: true, lookupErr: errors.New("HTTP 422")},
		{name: "prompt error", interactive: true, confirmErr: promptErr, wantPrompts: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, g, root := setupSubmitStack(t)
			s := style.NewWithColor(false)
			var lookups []int
			getPR := func(number int) (*github.PR, error) {
				lookups = append(lookups, number)
				if number == 2 {
					if tt.lookupErr != nil {
						return nil, tt.lookupErr
					}
					return &github.PR{State: "closed"}, nil
				}
				return &github.PR{State: "open"}, nil
			}
			prompts := 0
			confirm := func(string, bool) (bool, error) {
				prompts++
				return false, tt.confirmErr
			}
			kept, closed, err := checkSubmitPRs(cfg, tree.GetDescendants(root), false, tt.interactive, getPR, confirm, s)
			if !errors.Is(err, tt.confirmErr) || prompts != tt.wantPrompts {
				t.Fatalf("got %v, %d prompts, want %v, %d prompts", err, prompts, tt.confirmErr, tt.wantPrompts)
			}
			parent, _ := cfg.GetParent("middle")
			pr, _ := cfg.GetPR("middle")
			fork, _ := cfg.GetForkPoint("middle")
			base, _ := cfg.GetPRBase("middle")
			if parent != "base" || pr != 2 || fork != "fork" || base != "base" {
				t.Error("changed tracking for middle")
			}
			if tt.confirmErr != nil {
				if !slices.Equal(lookups, []int{1, 2}) {
					t.Errorf("continued after prompt error: %v", lookups)
				}
				return
			}
			if !slices.Equal(lookups, []int{1, 2, 3, 4, 5, 6}) || !slices.Equal(kept, tree.GetDescendants(root)) {
				t.Fatalf("expected entire stack, got lookups %v and branches %v", lookups, kept)
			}
			decisions := planPRDecisions(g, cfg, nil, root.Name, kept, SubmitOptions{}, closed, s)
			applyMustPushForSkippedAncestors(decisions)
			for _, d := range decisions {
				if d.node.Name == "middle" && tt.lookupErr == nil {
					if d.action != prActionSkip || !d.pushAnyway {
						t.Error("expected to skip closed PR but push its branch as a base")
					}
				} else if d.action != prActionUpdate {
					t.Errorf("expected normal update for %s", d.node.Name)
				}
			}
		})
	}
}

func TestSubmitSkipsPRLookup(t *testing.T) {
	cfg, dir := setupTestRepoWithDir(t)
	setupBranches(t, dir, cfg)
	root, err := tree.Build(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// A local bare origin exercises push-only without a GitHub repository.
	origin := t.TempDir()
	if err := exec.Command("git", "init", "--bare", origin).Run(); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "-C", dir, "remote", "add", "origin", origin).Run(); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	g := git.New(dir)
	for _, opts := range []SubmitOptions{{DryRun: true}, {PushOnly: true}} {
		if err := doSubmitPushAndPR(g, cfg, root, tree.GetDescendants(root), opts, style.New()); err != nil {
			t.Fatal(err)
		}
		if pr, err := cfg.GetPR("feature-a"); err != nil || pr != 42 {
			t.Errorf("tracking changed for %+v", opts)
		}
		if g.RemoteBranchExists("feature-a") != opts.PushOnly {
			t.Errorf("unexpected remote branch state for %+v", opts)
		}
	}
}

func resetSubmitFlags(t *testing.T) {
	t.Helper()
	oldDryRun := submitDryRunFlag
	oldCurrentOnly := submitCurrentOnlyFlag
	oldUpdateOnly := submitUpdateOnlyFlag
	oldPushOnly := submitPushOnlyFlag
	oldYes := submitYesFlag
	oldWeb := submitWebFlag
	oldFrom := submitFromFlag
	oldNoUpdateRefs := submitNoUpdateRefsFlag
	t.Cleanup(func() {
		submitDryRunFlag = oldDryRun
		submitCurrentOnlyFlag = oldCurrentOnly
		submitUpdateOnlyFlag = oldUpdateOnly
		submitPushOnlyFlag = oldPushOnly
		submitYesFlag = oldYes
		submitWebFlag = oldWeb
		submitFromFlag = oldFrom
		submitNoUpdateRefsFlag = oldNoUpdateRefs
	})
	submitDryRunFlag = false
	submitCurrentOnlyFlag = false
	submitUpdateOnlyFlag = false
	submitPushOnlyFlag = false
	submitYesFlag = false
	submitWebFlag = false
	submitFromFlag = ""
	submitNoUpdateRefsFlag = false
}

func TestSubmitContinuePreservesYesFlag(t *testing.T) {
	runGit := func(t *testing.T, dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_EDITOR=cat")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	commitFiles := func(t *testing.T, dir, msg string, files map[string]string) string {
		t.Helper()
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
			runGit(t, dir, "add", name)
		}
		runGit(t, dir, "commit", "-m", msg)
		return runGit(t, dir, "rev-parse", "HEAD")
	}

	tests := []struct {
		name    string
		yes     bool
		legacy  bool
		wantYes bool
	}{
		{name: "saved_yes_true", yes: true, wantYes: true},
		{name: "saved_yes_false", yes: false, wantYes: false},
		{name: "legacy_state_defaults_false", yes: false, legacy: true, wantYes: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetSubmitFlags(t)
			t.Setenv("GIT_EDITOR", "cat")

			cfg, dir := setupTestRepoWithDir(t)
			runGit(t, dir, "config", "core.editor", "cat")
			g := git.New(dir)
			trunk, err := g.CurrentBranch()
			if err != nil {
				t.Fatal(err)
			}
			origin := t.TempDir()
			runGit(t, origin, "init", "--bare")
			runGit(t, dir, "remote", "add", "origin", origin)

			baseTip := commitFiles(t, dir, "base files", map[string]string{"a.txt": "base-a\n", "b.txt": "base-b\n"})

			runGit(t, dir, "checkout", "-b", "feat-a")
			featATip := commitFiles(t, dir, "feat-a work", map[string]string{"a.txt": "feat-a\n"})
			runGit(t, dir, "checkout", "-b", "feat-b")
			commitFiles(t, dir, "feat-b work", map[string]string{"b.txt": "feat-b\n"})

			if err = errors.Join(
				cfg.SetTrunk(trunk),
				cfg.SetParent("feat-a", trunk),
				cfg.SetForkPoint("feat-a", baseTip),
				cfg.SetParent("feat-b", "feat-a"),
				cfg.SetForkPoint("feat-b", featATip),
			); err != nil {
				t.Fatal(err)
			}

			// Advance trunk on both files so feat-a and feat-b hit sequential conflicts.
			runGit(t, dir, "checkout", trunk)
			commitFiles(t, dir, "trunk conflicts", map[string]string{"a.txt": "trunk-a\n", "b.txt": "trunk-b\n"})
			runGit(t, dir, "push", "-u", "origin", trunk)

			t.Chdir(dir)
			submitYesFlag = tt.yes
			submitPushOnlyFlag = true

			if err = runSubmit(nil, nil); !errors.Is(err, ErrConflict) {
				t.Fatalf("runSubmit: got %v, want ErrConflict", err)
			}
			st, err := state.Load(g.GetGitDir())
			if err != nil {
				t.Fatalf("state.Load after conflict 1: %v", err)
			}
			if st.Operation != state.OperationSubmit || st.Current != "feat-a" || st.Yes != tt.wantYes {
				t.Fatalf("conflict 1 state = %+v, want submit/feat-a/yes=%v", st, tt.wantYes)
			}

			if tt.legacy {
				legacyRaw, mErr := json.Marshal(map[string]any{
					"current":       st.Current,
					"pending":       st.Pending,
					"original_head": st.OriginalHead,
					"operation":     st.Operation,
					"push_only":     st.PushOnly,
					"branches":      st.Branches,
					"update_refs":   st.UpdateRefs,
				})
				if mErr != nil {
					t.Fatal(mErr)
				}
				if wErr := os.WriteFile(filepath.Join(g.GetGitDir(), "STACK_CASCADE_STATE"), legacyRaw, 0644); wErr != nil {
					t.Fatal(wErr)
				}
			}

			// Flip global flag to verify continue uses persisted state, not submitYesFlag.
			submitYesFlag = !tt.wantYes

			if err = os.WriteFile(filepath.Join(dir, "a.txt"), []byte("resolved-a\n"), 0644); err != nil {
				t.Fatal(err)
			}
			runGit(t, dir, "add", "a.txt")
			if err = runContinue(nil, nil); !errors.Is(err, ErrConflict) {
				t.Fatalf("first runContinue: got %v, want ErrConflict", err)
			}
			st2, err := state.Load(g.GetGitDir())
			if err != nil {
				t.Fatalf("state.Load after conflict 2: %v", err)
			}
			if st2.Current != "feat-b" || st2.Yes != tt.wantYes {
				t.Fatalf("conflict 2 state = %+v, want feat-b/yes=%v", st2, tt.wantYes)
			}

			if err = os.WriteFile(filepath.Join(dir, "b.txt"), []byte("resolved-b\n"), 0644); err != nil {
				t.Fatal(err)
			}
			runGit(t, dir, "add", "b.txt")
			if err = runContinue(nil, nil); err != nil {
				t.Fatalf("second runContinue failed: %v", err)
			}
			if state.Exists(g.GetGitDir()) {
				t.Error("expected state file to be removed after continue")
			}
			if !g.RemoteBranchExists("feat-a") || !g.RemoteBranchExists("feat-b") {
				t.Error("expected resumed submit to push feat-a and feat-b")
			}
		})
	}
}

func TestSubmitYesResumedDecisions(t *testing.T) {
	tests := []struct {
		name       string
		yes        bool
		globalYes  bool
		wantPrompt bool
	}{
		{name: "explicit_yes_ignores_false_global", yes: true, globalYes: false, wantPrompt: false},
		{name: "explicit_no_ignores_true_global", yes: false, globalYes: true, wantPrompt: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetSubmitFlags(t)
			submitYesFlag = tt.globalYes
			s := style.NewWithColor(false)

			// 1. Closed/merged PR orphan check.
			cfg, g, root := setupSubmitStack(t)
			orphanPrompts := 0
			getPR := func(num int) (*github.PR, error) {
				if num == 2 {
					return &github.PR{State: "closed"}, nil
				}
				return &github.PR{State: "open"}, nil
			}
			confirm := func(string, bool) (bool, error) {
				orphanPrompts++
				return false, nil
			}
			if _, _, err := checkSubmitPRs(cfg, tree.GetDescendants(root), tt.yes, true, getPR, confirm, s); err != nil {
				t.Fatalf("checkSubmitPRs: %v", err)
			}
			if (orphanPrompts > 0) != tt.wantPrompt {
				t.Errorf("checkSubmitPRs prompted = %v, want %v", orphanPrompts > 0, tt.wantPrompt)
			}
			if tt.yes {
				assertSubmitOrphaned(t, cfg, g, "middle", "child-a", "grandchild", "child-b")
			} else if _, err := cfg.GetParent("middle"); err != nil {
				t.Errorf("expected middle to remain tracked when prompt declined: %v", err)
			}

			// 2. PR details prompt.
			detailsChecked := false
			title, body, skipped, err := promptForPRDetails("feat-a", "default title", "default body", tt.yes, func() bool {
				detailsChecked = true
				return false
			}, s)
			if err != nil || skipped || title != "default title" || body != "default body" {
				t.Fatalf("promptForPRDetails = (%q, %q, %v, %v)", title, body, skipped, err)
			}
			if detailsChecked != tt.wantPrompt {
				t.Errorf("promptForPRDetails checked interactive = %v, want %v", detailsChecked, tt.wantPrompt)
			}

			// 3. Draft PR ready-for-review prompt (shared by update and adopt paths).
			readyChecked := false
			promptMarkPRReady(nil, 10, "feat-a", "main", tt.yes, func() bool {
				readyChecked = true
				return false
			}, s)
			if readyChecked != tt.wantPrompt {
				t.Errorf("promptMarkPRReady checked interactive = %v, want %v", readyChecked, tt.wantPrompt)
			}
		})
	}
}

func TestSubmitCurrentUndoRestoresOrphanedDescendants(t *testing.T) {
	resetSubmitFlags(t)
	oldUndoForce := undoForce
	oldUndoDryRun := undoDryRun
	t.Cleanup(func() {
		undoForce = oldUndoForce
		undoDryRun = oldUndoDryRun
	})

	runGit := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	commitFile := func(dir, name, content, msg string) string {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		runGit(dir, "add", name)
		runGit(dir, "commit", "-m", msg)
		return runGit(dir, "rev-parse", "HEAD")
	}

	cfg, dir := setupTestRepoWithDir(t)
	g := git.New(dir)
	trunk, err := g.CurrentBranch()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.SetTrunk(trunk); err != nil {
		t.Fatal(err)
	}

	origin := t.TempDir()
	runGit(origin, "init", "--bare")
	runGit(dir, "remote", "add", "origin", origin)

	type branchSpec struct {
		name      string
		parent    string
		pr        int
		forkPoint string
		tip       string
	}
	specs := []branchSpec{
		{name: "base", parent: trunk, pr: 1},
		{name: "middle", parent: "base", pr: 2},
		{name: "child-a", parent: "middle", pr: 3},
		{name: "grandchild", parent: "child-a", pr: 4},
		{name: "child-b", parent: "middle", pr: 5},
		{name: "sibling", parent: "base", pr: 6},
	}
	byName := make(map[string]*branchSpec, len(specs))
	for i := range specs {
		spec := &specs[i]
		runGit(dir, "checkout", spec.parent)
		spec.forkPoint = runGit(dir, "rev-parse", "HEAD")
		runGit(dir, "checkout", "-b", spec.name)
		spec.tip = commitFile(dir, spec.name+".txt", spec.name+"\n", spec.name+" work")
		if err = errors.Join(
			cfg.SetParent(spec.name, spec.parent),
			cfg.SetPR(spec.name, spec.pr),
			cfg.SetForkPoint(spec.name, spec.forkPoint),
			cfg.SetPRBase(spec.name, spec.parent),
		); err != nil {
			t.Fatal(err)
		}
		byName[spec.name] = spec
	}

	// Advance base so middle needs restacking and descendants would too if selected.
	runGit(dir, "checkout", "base")
	commitFile(dir, "base-update.txt", "updated\n", "advance base")
	runGit(dir, "checkout", "middle")

	t.Chdir(dir)
	submitCurrentOnlyFlag = true
	submitPushOnlyFlag = true

	if err = runSubmit(nil, nil); err != nil {
		t.Fatalf("runSubmit --current failed: %v", err)
	}

	// Only middle should be restacked and pushed; descendants stay out of selection.
	middleAfterSubmit, err := g.GetTip("middle")
	if err != nil {
		t.Fatal(err)
	}
	if middleAfterSubmit == byName["middle"].tip {
		t.Fatal("expected middle to be restacked onto updated base")
	}
	if !g.RemoteBranchExists("middle") {
		t.Error("expected middle to be pushed to origin")
	}
	for _, name := range []string{"child-a", "grandchild", "child-b", "sibling"} {
		tip, tipErr := g.GetTip(name)
		if tipErr != nil {
			t.Fatal(tipErr)
		}
		if tip != byName[name].tip {
			t.Errorf("expected %s not to be restacked (got %s, want %s)", name, tip, byName[name].tip)
		}
		if g.RemoteBranchExists(name) {
			t.Errorf("expected %s not to be pushed with --current", name)
		}
	}

	// Undo snapshot saved before restack must include middle and its descendants only.
	snap, _, err := undo.LoadLatest(g.GetGitDir())
	if err != nil {
		t.Fatalf("undo.LoadLatest failed: %v", err)
	}
	for _, name := range []string{"middle", "child-a", "grandchild", "child-b"} {
		if _, ok := snap.Branches[name]; !ok {
			t.Errorf("expected undo snapshot to include %s", name)
		}
	}
	for _, name := range []string{"base", "sibling"} {
		if _, ok := snap.Branches[name]; ok {
			t.Errorf("expected undo snapshot not to include unrelated branch %s", name)
		}
	}

	// Simulate closed-PR orphaning for --current, which orphans middle and its descendants.
	root, err := tree.Build(cfg)
	if err != nil {
		t.Fatal(err)
	}
	middleNode := tree.FindNode(root, "middle")
	kept, _, err := checkSubmitPRs(
		cfg,
		[]*tree.Node{middleNode},
		true,
		false,
		func(int) (*github.PR, error) { return &github.PR{State: "closed"}, nil },
		nil,
		style.NewWithColor(false),
	)
	if err != nil {
		t.Fatalf("checkSubmitPRs failed: %v", err)
	}
	if len(kept) != 0 {
		t.Fatalf("expected middle to be removed from kept branches, got %v", kept)
	}
	assertSubmitOrphaned(t, cfg, g, "middle", "child-a", "grandchild", "child-b")

	// Undo must restore middle's pre-restack tip and tracking for middle and all descendants.
	undoForce = true
	undoDryRun = false
	if err = runUndo(nil, nil); err != nil {
		t.Fatalf("runUndo failed: %v", err)
	}

	for _, name := range []string{"middle", "child-a", "grandchild", "child-b"} {
		want := byName[name]
		tip, tipErr := g.GetTip(name)
		if tipErr != nil {
			t.Fatalf("GetTip(%s): %v", name, tipErr)
		}
		if tip != want.tip {
			t.Errorf("%s tip = %s, want %s", name, tip, want.tip)
		}
		parent, parentErr := cfg.GetParent(name)
		if parentErr != nil || parent != want.parent {
			t.Errorf("%s parent = (%q, %v), want (%q, nil)", name, parent, parentErr, want.parent)
		}
		pr, prErr := cfg.GetPR(name)
		if prErr != nil || pr != want.pr {
			t.Errorf("%s PR = (%d, %v), want (%d, nil)", name, pr, prErr, want.pr)
		}
		forkPoint, forkErr := cfg.GetForkPoint(name)
		if forkErr != nil || forkPoint != want.forkPoint {
			t.Errorf("%s forkPoint = (%q, %v), want (%q, nil)", name, forkPoint, forkErr, want.forkPoint)
		}
	}

	restoredRoot, err := tree.Build(cfg)
	if err != nil {
		t.Fatalf("tree.Build after undo: %v", err)
	}
	restoredMiddle := tree.FindNode(restoredRoot, "middle")
	if restoredMiddle == nil {
		t.Fatal("expected middle back in tree after undo")
	}
	var restoredDesc []string
	for _, n := range tree.GetDescendants(restoredMiddle) {
		restoredDesc = append(restoredDesc, n.Name)
	}
	if !slices.Equal(restoredDesc, []string{"child-a", "grandchild", "child-b"}) {
		t.Errorf("restored descendants = %v, want [child-a grandchild child-b]", restoredDesc)
	}
}
