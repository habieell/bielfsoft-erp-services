DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema='sc_assets'
      AND table_name='vehicle_usages'
      AND column_name='driver_id'
  ) THEN
    ALTER TABLE sc_assets.vehicle_usages
      ADD COLUMN driver_id UUID;
  END IF;
END $$;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_assets'
      AND table_name='vehicle_usages'
      AND constraint_name='vehicle_usages_driver_fk'
  ) THEN
    ALTER TABLE sc_assets.vehicle_usages
      ADD CONSTRAINT vehicle_usages_driver_fk
      FOREIGN KEY (driver_id)
      REFERENCES sc_user.users(id)
      ON DELETE SET NULL
      DEFERRABLE INITIALLY DEFERRED;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_vehicle_usages_driver_id
  ON sc_assets.vehicle_usages(driver_id);

CREATE INDEX IF NOT EXISTS idx_vehicle_usages_driver_time
  ON sc_assets.vehicle_usages(driver_id, start_time, end_time);