package gitlog

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"commit2excel/internal/model"
)

// recordSep delimits individual commits in git log output.
const recordSep = "---COMMIT_SEP_7f3a9b---"

// Read retrieves commits from a git repository.
// branch may be empty (uses default/HEAD). from/to may be nil (no time filter).
func Read(repoName, repoPath, branch string, from, to *time.Time) ([]model.CommitRecord, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return nil, fmt.Errorf("git not found in PATH: %w", err)
	}

	// %H=full hash, %an=author name, %ae=author email, %aI=ISO8601 strict, %B=full message body
	format := recordSep + "%n%H%n%an%n%ae%n%aI%n%B"
	args := []string{"--no-pager", "-C", repoPath, "log", "--format=" + format}

	if from != nil {
		// --after is exclusive, subtract 1s so commits at exactly 'from' are included
		args = append(args, "--after="+from.Add(-time.Second).Format("2006-01-02 15:04:05"))
	}
	if to != nil {
		// --before is exclusive, add 1s so commits at exactly 'to' are included
		args = append(args, "--before="+to.Add(time.Second).Format("2006-01-02 15:04:05"))
	}
	if branch != "" {
		args = append(args, branch)
	}

	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LANG=C.UTF-8")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git log failed: %w\n%s", err, strings.TrimSpace(stderr.String()))
	}

	output := strings.ReplaceAll(stdout.String(), "\r\n", "\n")
	return parseOutput(repoName, branch, output)
}

func parseOutput(repoName, branch, output string) ([]model.CommitRecord, error) {
	blocks := strings.Split(output, recordSep+"\n")
	var records []model.CommitRecord
	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		r, err := parseBlock(repoName, branch, block)
		if err != nil {
			continue // skip malformed block, keep going
		}
		records = append(records, r)
	}
	return records, nil
}

func parseBlock(repoName, branch, block string) (model.CommitRecord, error) {
	// lines: [0]=hash [1]=author name [2]=author email [3]=ISO time [4:]=full message body
	lines := strings.Split(block, "\n")
	if len(lines) < 4 {
		return model.CommitRecord{}, fmt.Errorf("need >=4 lines, got %d", len(lines))
	}

	t, _ := time.Parse(time.RFC3339, strings.TrimSpace(lines[3]))

	msg := ""
	if len(lines) > 4 {
		msg = strings.TrimSpace(strings.Join(lines[4:], "\n"))
	}

	return model.CommitRecord{
		RepoName:    repoName,
		RepoType:    "git",
		CommitID:    strings.TrimSpace(lines[0]),
		AuthorName:  strings.TrimSpace(lines[1]),
		AuthorEmail: strings.TrimSpace(lines[2]),
		CommitTime:  t,
		Message:     msg,
		Branch:      branch,
	}, nil
}
