package authorization

import "strings"

type Principal struct {
	UserID string
	Roles  []string
}

type Resource struct {
	Type  string
	ID    string
	Owner string
}

type Policy struct {
	// RolePermissions maps role names to allowed action names.
	RolePermissions map[string]map[string]bool
	// OwnerPermissions maps action names to operations allowed on owned resources.
	OwnerPermissions map[string]bool
}

func (p Policy) Allows(principal Principal, action string, resource Resource) bool {
	if principal.UserID == "" || strings.TrimSpace(action) == "" || resource.ID == "" || resource.Type == "" {
		return false
	}
	for _, role := range principal.Roles {
		if p.RolePermissions[role][action] {
			return true
		}
	}
	return p.OwnerPermissions[action] && resource.Owner != "" && resource.Owner == principal.UserID
}
