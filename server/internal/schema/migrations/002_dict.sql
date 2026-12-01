CREATE TABLE dict (
  id TEXT PRIMARY KEY,
  tenant_id TEXT NOT NULL REFERENCES tenant (id),
  name TEXT NOT NULL,
  status TEXT NOT NULL
);

CREATE TABLE dict_item (
  id TEXT PRIMARY KEY,
  dict_id TEXT NOT NULL REFERENCES dict (id),
  value_key TEXT NOT NULL,
  label TEXT NOT NULL,
  status TEXT NOT NULL,
  sort INTEGER NOT NULL
);
