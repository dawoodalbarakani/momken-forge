package authorization

import "testing"

func TestPolicyDeniesCrossUserObjectAccess(t *testing.T) {
	policy := Policy{
		RolePermissions: map[string]map[string]bool{"reader": {"document:read:any": true}},
		OwnerPermissions: map[string]bool{"document:read:own": true},
	}
	owner := Resource{Type:"document", ID:"doc-1", Owner:"user-1"}
	other := Resource{Type:"document", ID:"doc-2", Owner:"user-2"}
	if !policy.Allows(Principal{UserID:"user-1"}, "document:read:own", owner) { t.Fatal("owner should access own document") }
	if policy.Allows(Principal{UserID:"user-1"}, "document:read:own", other) { t.Fatal("user must not access another user's document") }
	if policy.Allows(Principal{UserID:"user-1"}, "document:delete:any", owner) { t.Fatal("unknown permission must be denied") }
}

func TestPolicyAllowsExplicitRolePermission(t *testing.T) {
	policy := Policy{RolePermissions: map[string]map[string]bool{"administrator": {"user:manage": true}}}
	if !policy.Allows(Principal{UserID:"admin-1", Roles:[]string{"administrator"}}, "user:manage", Resource{Type:"user", ID:"user-2"}) { t.Fatal("explicit role permission should be allowed") }
}

func TestPolicyDeniesIncompletePrincipalOrResource(t *testing.T) {
	policy := Policy{RolePermissions: map[string]map[string]bool{"administrator": {"*": true}}}
	if policy.Allows(Principal{Roles:[]string{"administrator"}}, "*", Resource{Type:"user", ID:"u1"}) { t.Fatal("missing principal ID must deny") }
	if policy.Allows(Principal{UserID:"u1", Roles:[]string{"administrator"}}, "*", Resource{}) { t.Fatal("missing resource must deny") }
}
