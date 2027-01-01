package postgres

import (
	"fmt"
	"testing"
	"time"

	"github.com/dawoodalbarakani/momken-forge/internal/authorization"
)

func TestLoadAuthorizationPolicyReadsPersistedRolePermissions(t *testing.T) {
	ctx, store := testStore(t)
	role := fmt.Sprintf("test-role-%d", time.Now().UnixNano())
	action := fmt.Sprintf("document:read:any:%d", time.Now().UnixNano())

	if _, err := store.pool.Exec(ctx, "INSERT INTO roles(name, description) VALUES($1, 'authorization test')", role); err != nil {
		t.Fatal(err)
	}
	defer store.pool.Exec(ctx, "DELETE FROM roles WHERE name=$1", role)
	if _, err := store.pool.Exec(ctx, "INSERT INTO permissions(name, description) VALUES($1, 'authorization test')", action); err != nil {
		t.Fatal(err)
	}
	defer store.pool.Exec(ctx, "DELETE FROM permissions WHERE name=$1", action)
	if _, err := store.pool.Exec(ctx, "INSERT INTO role_permissions(role_name, permission_name) VALUES($1, $2)", role, action); err != nil {
		t.Fatal(err)
	}

	policy, err := store.LoadAuthorizationPolicy(ctx)
	if err != nil {
		t.Fatalf("load authorization policy: %v", err)
	}
	resource := authorization.Resource{Type: "document", ID: "doc-1", Owner: "another-user"}
	if !policy.Allows(authorization.Principal{UserID: "user-1", Roles: []string{role}}, action, resource) {
		t.Fatal("persisted role permission should authorize the action")
	}
	if policy.Allows(authorization.Principal{UserID: "user-1"}, action, resource) {
		t.Fatal("permission must not be granted without the assigned role")
	}
	if policy.Allows(authorization.Principal{UserID: "user-1", Roles: []string{"unknown-role"}}, action, resource) {
		t.Fatal("unknown role must be denied")
	}
}
