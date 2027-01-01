-- Versioned baseline permission catalog. Administrator grants are role-level only;
-- this migration intentionally does not create users or administrator credentials.
INSERT INTO permissions(name, description) VALUES
 ('apps.read', 'View installed applications and their status'),
 ('apps.manage', 'Install, enable, disable, upgrade, or uninstall applications'),
 ('audit.read', 'Read security and administrative audit events'),
 ('documents.create', 'Create business documents'),
 ('documents.read.any', 'Read documents regardless of ownership'),
 ('documents.update.any', 'Update documents regardless of ownership'),
 ('documents.delete.any', 'Delete documents regardless of ownership'),
 ('documents.submit.any', 'Submit documents regardless of ownership'),
 ('documents.cancel.any', 'Cancel documents regardless of ownership'),
 ('extensions.manage', 'Install and manage trusted server extensions'),
 ('metadata.read', 'Read application metadata definitions'),
 ('metadata.manage', 'Create and change DocTypes, fields, forms, and layouts'),
 ('permissions.read', 'Read the permission catalog and role grants'),
 ('permissions.manage', 'Manage roles, permission definitions, and role grants'),
 ('reports.run', 'Run permission-filtered reports'),
 ('reports.manage', 'Create and manage report definitions'),
 ('settings.manage', 'Manage instance-wide settings'),
 ('users.read', 'Read user accounts'),
 ('users.manage', 'Create, disable, and manage user accounts'),
 ('workflows.manage', 'Create and manage workflow definitions')
ON CONFLICT (name) DO NOTHING;

-- The administrator role is the only role receiving the complete catalog by default.
INSERT INTO role_permissions(role_name, permission_name)
SELECT 'administrator', name FROM permissions
ON CONFLICT (role_name, permission_name) DO NOTHING;

-- Builders can configure application behavior but cannot administer identities or security.
INSERT INTO role_permissions(role_name, permission_name) VALUES
 ('builder', 'apps.read'),
 ('builder', 'metadata.read'),
 ('builder', 'metadata.manage'),
 ('builder', 'reports.run'),
 ('builder', 'reports.manage'),
 ('builder', 'workflows.manage')
ON CONFLICT (role_name, permission_name) DO NOTHING;

-- Business users receive document creation and report execution only. Ownership-scoped
-- read/update rules are deliberately not granted until a persisted owner policy exists.
INSERT INTO role_permissions(role_name, permission_name) VALUES
 ('business_user', 'documents.create'),
 ('business_user', 'reports.run')
ON CONFLICT (role_name, permission_name) DO NOTHING;
