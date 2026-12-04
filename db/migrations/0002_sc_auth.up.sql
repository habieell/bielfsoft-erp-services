
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid=t.typnamespace
                 WHERE t.typname='role' AND n.nspname='sc_auth') THEN
    CREATE TYPE sc_auth.role AS ENUM ('OWNER','ADMIN','HR','FINANCE','EMPLOYEE');
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_auth.auth (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email VARCHAR(255) UNIQUE NOT NULL,
  password VARCHAR(255) NOT NULL,
  role sc_auth.role NOT NULL DEFAULT 'EMPLOYEE',
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  last_login TIMESTAMP(6),
  password_changed_at TIMESTAMP(6),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_auth_role_active ON sc_auth.auth(role, is_active);

CREATE TABLE IF NOT EXISTS sc_auth.login_history (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  ip VARCHAR(64),
  user_agent VARCHAR(255),
  status VARCHAR(20) NOT NULL,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE FUNCTION sc_auth.set_updated_at() RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END; $$ LANGUAGE plpgsql;

DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname='trg_auth_updated') THEN
    CREATE TRIGGER trg_auth_updated BEFORE UPDATE ON sc_auth.auth
    FOR EACH ROW EXECUTE FUNCTION sc_auth.set_updated_at();
  END IF;
END $$;
