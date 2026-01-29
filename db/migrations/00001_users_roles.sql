-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS users (
  id           BIGSERIAL PRIMARY KEY,
  email        TEXT UNIQUE,
  phone        TEXT UNIQUE,
  name         TEXT NOT NULL,
  password_hash TEXT,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS roles (
  id         SMALLSERIAL PRIMARY KEY,
  code       TEXT NOT NULL UNIQUE,
  name       TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS user_roles (
  user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role_id     SMALLINT NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
  assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, role_id)
);

-- seed roles
INSERT INTO roles (code, name) VALUES
  ('client', 'Client'),
  ('owner', 'Owner'),
  ('organization', 'Organization'),
  ('admin', 'Admin')
ON CONFLICT (code) DO NOTHING;

INSERT INTO users (email, phone, name, password_hash) VALUES
  ('admin@urbex.local', '+70000000001', 'Urbex Admin', NULL),
  ('owner@urbex.local', '+70000000002', 'Test Owner', NULL),
  ('org@urbex.local',   '+70000000003', 'Test Org', NULL),
  ('client@urbex.local','+70000000004', 'Test Client', NULL)
ON CONFLICT DO NOTHING;

-- link roles
-- admin user -> admin + client
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.email = 'admin@urbex.local' AND r.code IN ('admin','client')
ON CONFLICT DO NOTHING;

-- owner user -> owner + client
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.email = 'owner@urbex.local' AND r.code IN ('owner','client')
ON CONFLICT DO NOTHING;

-- org user -> organization + client
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.email = 'org@urbex.local' AND r.code IN ('organization','client')
ON CONFLICT DO NOTHING;

-- client user -> client
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.email = 'client@urbex.local' AND r.code = 'client'
ON CONFLICT DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
