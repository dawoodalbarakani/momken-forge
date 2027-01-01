package identity

import "errors"

type RoleSummary struct {
	Name string `json:"name"`
	Description string `json:"description"`
}

type PermissionSummary struct {
	Name string `json:"name"`
	Description string `json:"description"`
}

var (
	ErrRoleNotFound = errors.New("role not found")
	ErrPermissionNotFound = errors.New("permission not found")
	ErrImmutableRole = errors.New("role grants are immutable")
	ErrPermissionDelegation = errors.New("permission cannot be delegated")
)
