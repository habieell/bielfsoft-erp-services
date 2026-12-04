DROP TRIGGER IF EXISTS trg_auth_updated ON sc_auth.auth;
DROP FUNCTION IF EXISTS sc_auth.set_updated_at();
DROP TABLE IF EXISTS sc_auth.login_history;
DROP TABLE IF EXISTS sc_auth.auth;
DO $$ BEGIN
  IF EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid=t.typnamespace
             WHERE t.typname='role' AND n.nspname='sc_auth') THEN
    DROP TYPE sc_auth.role;
  END IF;
END $$;
