package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dawoodalbarakani/momken-forge/internal/identity"
)

func TestReplaceRolePermissionsIsAtomicAndAudited(t *testing.T) {
	ctx, store := testStore(t)
	id := fmt.Sprintf("role-admin-%d", time.Now().UnixNano())
	hash, err := identity.HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	if err := store.CreateUser(ctx, identity.User{ID:id, Email:id+"@example.test", PasswordHash:hash}, []string{"administrator"}); err != nil { t.Fatal(err) }
	defer store.pool.Exec(context.Background(), "DELETE FROM users WHERE id=$1", id)
	originalGrants, err := store.ListRolePermissions(ctx, "builder")
	if err != nil { t.Fatal(err) }
	defer func() {
		if err := store.ReplaceRolePermissions(context.Background(), "builder", originalGrants, id); err != nil { t.Errorf("restore builder grants after test: %v", err) }
	}()

	if err := store.ReplaceRolePermissions(ctx, "builder", []string{"metadata.read", "reports.run", "metadata.read"}, id); err != nil { t.Fatal(err) }
	grants, err := store.ListRolePermissions(ctx, "builder")
	if err != nil { t.Fatal(err) }
	if len(grants) != 2 || grants[0] != "metadata.read" || grants[1] != "reports.run" { t.Fatalf("unexpected grants: %#v", grants) }
	var action, role string
	if err := store.pool.QueryRow(ctx, `SELECT action, details->>'role' FROM audit_events WHERE actor_id=$1 ORDER BY id DESC LIMIT 1`, id).Scan(&action, &role); err != nil { t.Fatal(err) }
	if action != "security.role_permissions_replaced" || role != "builder" { t.Fatalf("unexpected audit: %s %s", action, role) }
}

func TestReplaceRolePermissionsRejectsPrivilegeEscalationAndPreservesExistingGrants(t *testing.T) {
	ctx, store := testStore(t)
	id := fmt.Sprintf("role-admin-%d", time.Now().UnixNano())
	hash, err := identity.HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	if err := store.CreateUser(ctx, identity.User{ID:id, Email:id+"@example.test", PasswordHash:hash}, []string{"administrator"}); err != nil { t.Fatal(err) }
	defer store.pool.Exec(context.Background(), "DELETE FROM users WHERE id=$1", id)
	before, err := store.ListRolePermissions(ctx, "builder")
	if err != nil { t.Fatal(err) }
	if err := store.ReplaceRolePermissions(ctx, "builder", []string{"permissions.manage"}, id); err == nil { t.Fatal("expected privileged grant to be rejected") }
	after, err := store.ListRolePermissions(ctx, "builder")
	if err != nil { t.Fatal(err) }
	if fmt.Sprint(before) != fmt.Sprint(after) { t.Fatalf("failed update changed grants: before=%v after=%v", before, after) }
}

func TestReplaceRolePermissionsCannotModifyAdministratorOrUnknownPermission(t *testing.T) {
	ctx, store := testStore(t)
	id := fmt.Sprintf("role-admin-%d", time.Now().UnixNano())
	hash, err := identity.HashPassword("correct horse battery staple")
	if err != nil { t.Fatal(err) }
	if err := store.CreateUser(ctx, identity.User{ID:id, Email:id+"@example.test", PasswordHash:hash}, []string{"administrator"}); err != nil { t.Fatal(err) }
	defer store.pool.Exec(context.Background(), "DELETE FROM users WHERE id=$1", id)
	adminBefore, err := store.ListRolePermissions(ctx, "administrator")
	if err != nil { t.Fatal(err) }
	if err := store.ReplaceRolePermissions(ctx, "administrator", nil, id); err == nil { t.Fatal("administrator grants must be immutable") }
	if err := store.ReplaceRolePermissions(ctx, "builder", []string{"not.a.real.permission"}, id); err == nil { t.Fatal("unknown permission must be rejected") }
	adminAfter, err := store.ListRolePermissions(ctx, "administrator")
	if err != nil { t.Fatal(err) }
	if fmt.Sprint(adminBefore) != fmt.Sprint(adminAfter) { t.Fatal("administrator grants changed") }
}

func TestReplaceRolePermissionsRejectsMissingAuditActorWithoutMutation(t *testing.T) {
	ctx, store := testStore(t)
	before, err := store.ListRolePermissions(ctx, "builder")
	if err != nil { t.Fatal(err) }
	if err := store.ReplaceRolePermissions(ctx, "builder", []string{"metadata.read"}, " "); err == nil { t.Fatal("missing audit actor must be rejected") }
	after, err := store.ListRolePermissions(ctx, "builder")
	if err != nil { t.Fatal(err) }
	if fmt.Sprint(before) != fmt.Sprint(after) { t.Fatal("invalid request changed grants") }
}
