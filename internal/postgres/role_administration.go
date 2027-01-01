package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/dawoodalbarakani/momken-forge/internal/identity"
)

func (s *Store) ListRoles(ctx context.Context) ([]identity.RoleSummary, error) {
	rows, err := s.pool.Query(ctx, `SELECT name, description FROM roles ORDER BY name`)
	if err != nil { return nil, fmt.Errorf("list roles: %w", err) }
	defer rows.Close()
	result := make([]identity.RoleSummary, 0)
	for rows.Next() {
		var item identity.RoleSummary
		if err := rows.Scan(&item.Name, &item.Description); err != nil { return nil, fmt.Errorf("scan role: %w", err) }
		result = append(result, item)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate roles: %w", err) }
	return result, nil
}

func (s *Store) ListPermissions(ctx context.Context) ([]identity.PermissionSummary, error) {
	rows, err := s.pool.Query(ctx, `SELECT name, description FROM permissions ORDER BY name`)
	if err != nil { return nil, fmt.Errorf("list permissions: %w", err) }
	defer rows.Close()
	result := make([]identity.PermissionSummary, 0)
	for rows.Next() {
		var item identity.PermissionSummary
		if err := rows.Scan(&item.Name, &item.Description); err != nil { return nil, fmt.Errorf("scan permission: %w", err) }
		result = append(result, item)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate permissions: %w", err) }
	return result, nil
}

func (s *Store) ListRolePermissions(ctx context.Context, role string) ([]string, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM roles WHERE name=$1)`, role).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check role: %w", err)
	}
	if !exists { return nil, fmt.Errorf("%w: %s", identity.ErrRoleNotFound, role) }
	rows, err := s.pool.Query(ctx, `SELECT permission_name FROM role_permissions WHERE role_name=$1 ORDER BY permission_name`, role)
	if err != nil { return nil, fmt.Errorf("list role permissions: %w", err) }
	defer rows.Close()
	result := make([]string, 0)
	for rows.Next() {
		var permission string
		if err := rows.Scan(&permission); err != nil { return nil, fmt.Errorf("scan role permission: %w", err) }
		result = append(result, permission)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate role permissions: %w", err) }
	return result, nil
}

// ReplaceRolePermissions atomically replaces a role's grants and writes an audit event.
func (s *Store) ReplaceRolePermissions(ctx context.Context, role string, permissions []string, actorID string) error {
	role, actorID = strings.TrimSpace(role), strings.TrimSpace(actorID)
	if role == "" || actorID == "" { return errors.New("role and audit actor are required") }
	if role == "administrator" { return identity.ErrImmutableRole }

	unique := make(map[string]struct{}, len(permissions))
	for _, permission := range permissions {
		permission = strings.TrimSpace(permission)
		if permission == "" { return errors.New("permission names must not be empty") }
		unique[permission] = struct{}{}
	}
	names := make([]string, 0, len(unique))
	for permission := range unique { names = append(names, permission) }
	sort.Strings(names)

	tx, err := s.pool.Begin(ctx)
	if err != nil { return fmt.Errorf("begin role permission update: %w", err) }
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM roles WHERE name=$1)`, role).Scan(&exists); err != nil {
		return fmt.Errorf("check role: %w", err)
	}
	if !exists { return fmt.Errorf("%w: %s", identity.ErrRoleNotFound, role) }

	for _, permission := range names {
		if permission == "permissions.manage" { return identity.ErrPermissionDelegation }
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM permissions WHERE name=$1)`, permission).Scan(&exists); err != nil {
			return fmt.Errorf("check permission %q: %w", permission, err)
		}
		if !exists { return fmt.Errorf("%w: %s", identity.ErrPermissionNotFound, permission) }
	}

	if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_name=$1`, role); err != nil {
		return fmt.Errorf("replace role grants: %w", err)
	}
	for _, permission := range names {
		if _, err := tx.Exec(ctx, `INSERT INTO role_permissions(role_name, permission_name) VALUES($1,$2)`, role, permission); err != nil {
			return fmt.Errorf("grant permission %q: %w", permission, err)
		}
	}
	details, err := json.Marshal(map[string]any{"role": role, "permissions": names})
	if err != nil { return fmt.Errorf("encode role permission audit: %w", err) }
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events(action, actor_id, details)
		VALUES('security.role_permissions_replaced', $1, $2::jsonb)
	`, actorID, string(details)); err != nil {
		return fmt.Errorf("audit role permission update: %w", err)
	}
	if err := tx.Commit(ctx); err != nil { return fmt.Errorf("commit role permission update: %w", err) }
	return nil
}
