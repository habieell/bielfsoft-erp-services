DROP TABLE IF EXISTS sc_assets.vehicle_usages CASCADE;
DROP TABLE IF EXISTS sc_assets.vehicles CASCADE;

DROP FUNCTION IF EXISTS sc_assets.set_vehicle_usage_status();

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'vehicle_usage_status'
      AND n.nspname = 'sc_assets'
  ) THEN
    DROP TYPE sc_assets.vehicle_usage_status;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'vehicle_kind'
      AND n.nspname = 'sc_assets'
  ) THEN
    DROP TYPE sc_assets.vehicle_kind;
  END IF;
END $$;