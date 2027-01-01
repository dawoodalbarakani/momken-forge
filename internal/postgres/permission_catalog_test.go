package postgres

import "testing"

func TestPermissionCatalogMigrationSeedsLeastPrivilegeRoleGrants(t *testing.T) {
	ctx, store := testStore(t)

	expected := []string{
		"apps.read", "apps.manage", "audit.read", "documents.create",
		"documents.read.any", "documents.update.any", "documents.delete.any",
		"documents.submit.any", "documents.cancel.any", "extensions.manage",
		"metadata.read", "metadata.manage", "permissions.read", "permissions.manage",
		"reports.run", "reports.manage", "settings.manage", "users.read",
		"users.manage", "workflows.manage",
	}
	for _, permission := range expected {
		var granted bool
		err := store.pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM role_permissions
				WHERE role_name = 'administrator' AND permission_name = $1
			)
		`, permission).Scan(&granted)
		if err != nil {
			t.Fatalf("check administrator grant for %q: %v", permission, err)
		}
		if !granted {
			t.Errorf("administrator is missing permission %q", permission)
		}
	}

	var builderCanManageUsers, businessCanReadAny bool
	if err := store.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM role_permissions WHERE role_name='builder' AND permission_name='users.manage'),
		       EXISTS (SELECT 1 FROM role_permissions WHERE role_name='business_user' AND permission_name='documents.read.any')
	`).Scan(&builderCanManageUsers, &businessCanReadAny); err != nil {
		t.Fatal(err)
	}
	if builderCanManageUsers {
		t.Fatal("builder must not manage user accounts")
	}
	if businessCanReadAny {
		t.Fatal("business_user must not receive unrestricted document read access")
	}
}
