package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Input limits. They restate the column CHECKs in db/migrations, so a rejection
// names the field instead of arriving as a driver error.
const (
	MaxReferenceChars = 40
	MaxTitleChars     = 120
	MaxFilenameChars  = 200
	MaxSourceChars    = 2000000
)

// RunInput is a run somebody asked to keep: which file, under what reference,
// replayed on what date.
type RunInput struct {
	Reference string
	Title     string
	Filename  string
	RunDate   Date
	Source    string
}

// Validate checks a save request against the same rules the column constraints
// enforce, plus the two cross-field rules no column constraint can express.
func (in RunInput) Validate() FieldErrors {
	errs := FieldErrors{}

	ref := strings.TrimSpace(in.Reference)
	switch {
	case ref == "":
		errs.Add("reference", "a reference is needed so the run can be found again")
	case utf8.RuneCountInString(ref) > MaxReferenceChars:
		errs.Add("reference", "the reference must be 40 characters or fewer")
	case strings.HasPrefix(strings.ToUpper(ref), SampleReferencePrefix):
		// The interface labels a run whose reference starts with the marker as
		// sample data. A real run must not be able to wear that label, or the
		// marker stops meaning anything in either direction.
		errs.Add("reference", "a reference starting with "+SampleReferencePrefix+
			" is reserved for the sample runs, which are made up")
	}

	if n := utf8.RuneCountInString(strings.TrimSpace(in.Title)); n < 1 || n > MaxTitleChars {
		errs.Add("title", "the title must be between 1 and 120 characters")
	}
	if n := utf8.RuneCountInString(strings.TrimSpace(in.Filename)); n < 1 || n > MaxFilenameChars {
		errs.Add("filename", "the file name must be between 1 and 200 characters")
	}
	if in.RunDate.IsZero() {
		errs.Add("runDate", "the date the file was replayed is needed")
	}
	if in.Source == "" {
		errs.Add("source", "there is no file content to replay")
	} else if utf8.RuneCountInString(in.Source) > MaxSourceChars {
		errs.Add("source", fmt.Sprintf(
			"this app does not save a file longer than %d characters", MaxSourceChars))
	}
	return errs
}

// Run is a saved run: the file it was produced from, and the findings that came
// out of it.
type Run struct {
	ID           int64
	Reference    string
	Title        string
	Filename     string
	RunDate      Date
	Source       string
	RowCount     int
	FindingCount int
	Provenance   Source
	Findings     []Finding
}

// IsSample reports whether this run is one of the made-up ones.
func (r Run) IsSample() bool {
	return strings.HasPrefix(strings.ToUpper(r.Reference), SampleReferencePrefix)
}
