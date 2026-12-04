DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_assets'
      AND table_name='vehicle_usages'
      AND constraint_name='vehicle_usages_driver_fk'
  ) THEN
    ALTER TABLE sc_assets.vehicle_usages
      DROP CONSTRAINT vehicle_usages_driver_fk;
  END IF;
END $$;

DROP INDEX IF EXISTS sc_assets.idx_vehicle_usages_driver_time;
DROP INDEX IF EXISTS sc_assets.idx_vehicle_usages_driver_id;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema='sc_assets'
      AND table_name='vehicle_usages'
      AND column_name='driver_id'
  ) THEN
    ALTER TABLE sc_assets.vehicle_usages
      DROP COLUMN driver_id;
  END IF;
END $$;