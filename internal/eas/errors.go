package eas

import "github.com/elevenode/terraform-provider-expo/internal/eas/errs"

// ErrNotFound reports that the requested EAS object does not exist (any more),
// e.g. because it was deleted outside Terraform. Test for it with errors.Is.
var ErrNotFound = errs.ErrNotFound
