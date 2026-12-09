package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"

	"github.com/maxya/TapePilot/internal/hostfile"
	"github.com/maxya/TapePilot/internal/qualification"
)

// Open only a pinned regular document. A mistaken device path must never cause
// even a read-only tape open when evaluating an offline evidence submission.
func checkQualification(filename string, out io.Writer) (err error) {
	absolute, e := filepath.Abs(filename)
	if e != nil {
		return e
	}
	raw, e := hostfile.Read(absolute, 0, 1<<20)
	if e != nil {
		return e
	}
	report, e := qualification.Check(bytes.NewReader(raw))
	if e != nil {
		return e
	}
	if e = json.NewEncoder(out).Encode(report); e != nil {
		return e
	}
	if !report.EligibleForOperatorReview {
		return errors.New("mandatory physical evidence remains outstanding")
	}
	return nil
}
