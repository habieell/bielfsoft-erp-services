
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_extension WHERE extname='pgcrypto') THEN
    CREATE EXTENSION pgcrypto;
  END IF;
END $$;

SET TIME ZONE 'Asia/Jakarta';
DO $$ BEGIN
  EXECUTE 'ALTER DATABASE ' || quote_ident(current_database()) || ' SET TIMEZONE TO ''Asia/Jakarta''';
END $$;

DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname='sc_auth') THEN CREATE SCHEMA sc_auth; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname='sc_company') THEN CREATE SCHEMA sc_company; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname='sc_user') THEN CREATE SCHEMA sc_user; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname='sc_contract') THEN CREATE SCHEMA sc_contract; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname='sc_attendance') THEN CREATE SCHEMA sc_attendance; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname='sc_payroll') THEN CREATE SCHEMA sc_payroll; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname='sc_assets') THEN CREATE SCHEMA sc_assets; END IF;
END $$;
