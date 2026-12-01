package store

import "errors"

var (
	ErrBootstrapCredentialsMissing = errors.New("bootstrap credentials missing")
	ErrNotAllowed                  = errors.New("not allowed")
	ErrNotFound                    = errors.New("not found")
	ErrDisabledTenantUndecided     = errors.New("disabled tenant access is undecided")
)
