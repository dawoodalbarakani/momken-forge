package postgres

import (
	"context"
	"fmt"

	"github.com/dawoodalbarakani/momken-forge/internal/authorization"
)

// LoadAuthorizationPolicy returns a server-side snapshot of the persisted role
// permission catalog. Callers must fail closed if loading this policy fails.
func (s *Store) LoadAuthorizationPolicy(ctx context.Context) (authorization.Policy, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT role_name, permission_name
		FROM role_permissions
		ORDER BY role_name, permission_name
	`)
	if err != nil {
		return authorization.Policy{}, fmt.Errorf("load role permissions: %w", err)
	}
	defer rows.Close()

	policy := authorization.Policy{
		RolePermissions: make(map[string]map[string]bool),
		OwnerPermissions: make(map[string]bool),
	}
	for rows.Next() {
		var role, permission string
		if err := rows.Scan(&role, &permission); err != nil {
			return authorization.Policy{}, fmt.Errorf("scan role permission: %w", err)
		}
		if _, ok := policy.RolePermissions[role]; !ok {
			policy.RolePermissions[role] = make(map[string]bool)
		}
		policy.RolePermissions[role][permission] = true
	}
	if err := rows.Err(); err != nil {
		return authorization.Policy{}, fmt.Errorf("iterate role permissions: %w", err)
	}
	return policy, nil
}
