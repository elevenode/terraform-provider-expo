// Package errs holds sentinel errors shared by the EAS API services and their
// callers. It has no dependencies so any package can import it without cycles.
package errs

import "errors"

// ErrNotFound reports that the requested EAS object does not exist (any more).
// API services wrap it, so callers test for it with errors.Is.
var ErrNotFound = errors.New("not found")
