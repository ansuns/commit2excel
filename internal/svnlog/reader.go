package svnlog

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"commit2excel/internal/model"
)

type xmlLog struct {
	Entries []xmlEntry `xml:"logentry"`
}

type xmlEntry struct {
	Revision string   `xml:"revision,attr"`
	Author   string   `xml:"author"`
	Date     string   `xml:"date"`
	Msg      string   `xml:"msg"`
	Paths    xmlPaths `xml:"paths"`
}

type xmlPaths struct {
	Items []struct{} `xml:"path"`
}

// Read retrieves commits from an SVN working copy or repository URL.
// from/to may be nil (no time filter). Author email is always empty for SVN.
func Read(repoName, path string, from, to *time.Time) ([]model.CommitRecord, error) {
	if _, err := exec.LookPath("svn"); err != nil {
		return nil, fmt.Errorf("svn not found in PATH: %w", err)
	}

	args := []string{"log", path, "--xml"}
	if from != nil || to != nil {
		revFrom := "1"
		if from != nil {
			revFrom = "{" + from.Format("2006-01-02") + "}"
		}
		revTo := "HEAD"
		if to != nil {
			// Add one day so the full last calendar day is included
			revTo = "{" + to.AddDate(0, 0, 1).Format("2006-01-02") + "}"
		}
		args = append(args, "--revision", revFrom+":"+revTo)
	}

	cmd := exec.Command("svn", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errStr := stderr.String()
		// Treat "no revisions in range" as empty result, not an error
		if strings.Contains(errStr, "No revisions exist") ||
			strings.Contains(errStr, "No such revision") {
			return nil, nil
		}
		return nil, fmt.Errorf("svn log failed: %w\n%s", err, strings.TrimSpace(errStr))
	}

	return parseXML(repoName, stdout.Bytes())
}

func parseXML(repoName string, data []byte) ([]model.CommitRecord, error) {
	var log xmlLog
	if err := xml.Unmarshal(data, &log); err != nil {
		return nil, fmt.Errorf("parse svn xml: %w", err)
	}

	records := make([]model.CommitRecord, 0, len(log.Entries))
	for _, e := range log.Entries {
		t, _ := time.Parse(time.RFC3339Nano, strings.TrimSpace(e.Date))
		records = append(records, model.CommitRecord{
			RepoName:     repoName,
			RepoType:     "svn",
			CommitID:     "r" + strings.TrimSpace(e.Revision),
			AuthorName:   strings.TrimSpace(e.Author),
			AuthorEmail:  "",
			CommitTime:   t.Local(),
			Message:      strings.TrimSpace(e.Msg),
			Branch:       "",
			FilesChanged: len(e.Paths.Items),
		})
	}
	return records, nil
}
