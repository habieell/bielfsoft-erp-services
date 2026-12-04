DROP TABLE IF EXISTS sc_log.activity_logs CASCADE;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'log_action'
      AND n.nspname = 'sc_log'
  ) THEN
    DROP TYPE sc_log.log_action;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'log_category'
      AND n.nspname = 'sc_log'
  ) THEN
    DROP TYPE sc_log.log_category;
  END IF;
END $$;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1
    FROM information_schema.schemata
    WHERE schema_name = 'sc_log'
  ) THEN
    EXECUTE 'DROP SCHEMA sc_log CASCADE';
  END IF;
END $$;