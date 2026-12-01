CREATE TABLE schema_migration (
  version TEXT PRIMARY KEY,
  applied_at TEXT NOT NULL
);

CREATE TABLE platform_account (
  id TEXT PRIMARY KEY,
  username TEXT NOT NULL,
  password_hash TEXT NOT NULL,
  must_change_password INTEGER NOT NULL CHECK (must_change_password IN (0, 1)),
  status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
  created_at TEXT NOT NULL
);

CREATE INDEX platform_account_username_idx ON platform_account (username);

CREATE TABLE tenant (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('active', 'disabled')),
  created_at TEXT NOT NULL,
  created_by_platform_account_id TEXT NOT NULL REFERENCES platform_account (id)
);

CREATE TABLE tenant_admin_grant (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL REFERENCES tenant (id),
  platform_account_id TEXT NOT NULL REFERENCES platform_account (id),
  granted_by_platform_account_id TEXT NOT NULL REFERENCES platform_account (id),
  granted_at TEXT NOT NULL,
  UNIQUE (tenant_id, platform_account_id)
);

CREATE TABLE auth_session (
  id_hash TEXT PRIMARY KEY,
  subject_type TEXT NOT NULL,
  subject_id TEXT NOT NULL,
  created_at TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  current_tenant_id TEXT REFERENCES tenant (id),
  csrf_token TEXT NOT NULL,
  revoked_at TEXT
);

CREATE TABLE audit_log (
  id TEXT PRIMARY KEY,
  at TEXT NOT NULL,
  actor_type TEXT NOT NULL,
  actor_id TEXT,
  actor_label TEXT,
  tenant_id TEXT,
  action TEXT NOT NULL,
  object_type TEXT,
  object_id TEXT,
  summary TEXT NOT NULL
);

CREATE INDEX audit_log_at_idx ON audit_log (at, id);

CREATE TABLE org_unit (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL REFERENCES tenant (id),
  parent_id TEXT,
  name TEXT NOT NULL
);

CREATE TABLE role (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL REFERENCES tenant (id),
  name TEXT NOT NULL
);

CREATE TABLE role_menu (
  role_id TEXT NOT NULL REFERENCES role (id),
  menu_key TEXT NOT NULL,
  position INTEGER NOT NULL,
  PRIMARY KEY (role_id, menu_key)
);

CREATE TABLE role_data_scope (
  role_id TEXT PRIMARY KEY REFERENCES role (id),
  scope TEXT NOT NULL CHECK (scope IN ('self', 'org', 'org_and_descendants', 'all'))
);
