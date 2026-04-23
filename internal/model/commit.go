package model

import "time"

// CommitRecord is the unified commit structure for both git and SVN.
type CommitRecord struct {
	RepoName     string
	RepoType     string // "git" | "svn"
	CommitID     string // git: full SHA-1; svn: "r<revision>"
	AuthorName   string
	AuthorEmail  string // empty for SVN (not available in svn log)
	CommitTime   time.Time
	Message      string
	Branch       string // git: branch from config or ""; svn: always ""
	FilesChanged int    // 0 if not collected
}

// RepoResult captures the outcome of reading one repository.
type RepoResult struct {
	RepoName string
	Success  bool
	Records  int
	Err      error
}
