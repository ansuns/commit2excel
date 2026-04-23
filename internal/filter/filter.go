package filter

import (
	"strings"

	"commit2excel/internal/config"
	"commit2excel/internal/model"
)

// Apply returns only records that satisfy the filter criteria.
//
// Logic:
//   - author_emails list: OR  (any email match passes)
//   - author_names  list: OR  (any name match passes)
//   - between email and name: AND (both must pass when both lists are non-empty)
//   - empty list = criterion not applied
func Apply(records []model.CommitRecord, f config.FilterConfig) []model.CommitRecord {
	if len(f.AuthorEmails) == 0 && len(f.AuthorNames) == 0 {
		return records
	}
	out := make([]model.CommitRecord, 0, len(records))
	for _, r := range records {
		if passes(r, f) {
			out = append(out, r)
		}
	}
	return out
}

func passes(r model.CommitRecord, f config.FilterConfig) bool {
	emailOK := len(f.AuthorEmails) == 0 || containsCI(f.AuthorEmails, r.AuthorEmail)
	nameOK := len(f.AuthorNames) == 0 || containsCI(f.AuthorNames, r.AuthorName)
	return emailOK && nameOK
}

func containsCI(list []string, value string) bool {
	lower := strings.ToLower(value)
	for _, s := range list {
		if strings.ToLower(strings.TrimSpace(s)) == lower {
			return true
		}
	}
	return false
}
