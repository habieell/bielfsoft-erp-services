DO $$
DECLARE
  t text;
BEGIN
  FOR t IN
    SELECT unnest(ARRAY[
      'jobdesk',
      'positions',
      'work_schedules_days',
      'work_schedules',
      'position_levels',
      'departments',
      'office_addresses',
      'offices',
      'companies'
    ])
  LOOP
    EXECUTE format('DROP TABLE IF EXISTS sc_company.%I CASCADE;', t);
  END LOOP;
END $$;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'company_status'
      AND n.nspname = 'sc_company'
  ) THEN
    DROP TYPE sc_company.company_status;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'office_type'
      AND n.nspname = 'sc_company'
  ) THEN
    DROP TYPE sc_company.office_type;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'weekday'
      AND n.nspname = 'sc_company'
  ) THEN
    DROP TYPE sc_company.weekday;
  END IF;
END $$;

DROP FUNCTION IF EXISTS sc_company.set_updated_at();