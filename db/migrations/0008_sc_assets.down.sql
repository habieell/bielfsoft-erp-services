DROP TRIGGER IF EXISTS trg_asset_files_updated ON sc_assets.asset_files;
DROP TRIGGER IF EXISTS trg_asset_assignments_updated ON sc_assets.asset_assignments;
DROP TRIGGER IF EXISTS trg_assets_updated ON sc_assets.assets;
DROP TRIGGER IF EXISTS trg_asset_categories_updated ON sc_assets.asset_categories;

DROP FUNCTION IF EXISTS sc_assets.set_updated_at() CASCADE;

DROP TABLE IF EXISTS sc_assets.asset_files CASCADE;
DROP TABLE IF EXISTS sc_assets.asset_assignments CASCADE;
DROP TABLE IF EXISTS sc_assets.assets CASCADE;
DROP TABLE IF EXISTS sc_assets.asset_categories CASCADE;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'asset_file_type' AND n.nspname = 'sc_assets'
  ) THEN
    DROP TYPE sc_assets.asset_file_type;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'asset_assignment_status' AND n.nspname = 'sc_assets'
  ) THEN
    DROP TYPE sc_assets.asset_assignment_status;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'asset_tracking_mode' AND n.nspname = 'sc_assets'
  ) THEN
    DROP TYPE sc_assets.asset_tracking_mode;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'asset_condition' AND n.nspname = 'sc_assets'
  ) THEN
    DROP TYPE sc_assets.asset_condition;
  END IF;
END $$;