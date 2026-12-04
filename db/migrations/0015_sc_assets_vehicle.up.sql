DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'vehicle_kind'
      AND n.nspname = 'sc_assets'
  ) THEN
    CREATE TYPE sc_assets.vehicle_kind AS ENUM ('CAR','MOTORCYCLE','TRUCK','BUS','OTHER');
  END IF;
END $$;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'vehicle_usage_status'
      AND n.nspname = 'sc_assets'
  ) THEN
    CREATE TYPE sc_assets.vehicle_usage_status AS ENUM ('BOOKED','IN_USE','COMPLETED');
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_assets.vehicles (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id UUID NOT NULL,
  office_id UUID,
  kind sc_assets.vehicle_kind NOT NULL,
  brand VARCHAR(100) NOT NULL,
  model VARCHAR(100),
  plate_number VARCHAR(20) NOT NULL,
  manufacture_year INT,
  color VARCHAR(50),
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT vehicles_company_fk
    FOREIGN KEY (company_id)
    REFERENCES sc_company.companies(id)
    ON DELETE CASCADE,
  CONSTRAINT vehicles_office_fk
    FOREIGN KEY (office_id)
    REFERENCES sc_company.offices(id)
    ON DELETE SET NULL,
  CONSTRAINT vehicles_plate_number_unique UNIQUE (plate_number),
  CONSTRAINT vehicles_manufacture_year_check
    CHECK (
      manufacture_year IS NULL
      OR (
        manufacture_year >= 1950
        AND manufacture_year <= EXTRACT(YEAR FROM NOW())::INT + 1
      )
    )
);

CREATE INDEX IF NOT EXISTS idx_vehicles_company_id ON sc_assets.vehicles(company_id);
CREATE INDEX IF NOT EXISTS idx_vehicles_office_id ON sc_assets.vehicles(office_id);
CREATE INDEX IF NOT EXISTS idx_vehicles_kind ON sc_assets.vehicles(kind);

CREATE TABLE IF NOT EXISTS sc_assets.vehicle_usages (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  vehicle_id UUID NOT NULL,
  user_id UUID,
  business_trip_id UUID,
  purpose TEXT,
  origin TEXT,
  destination TEXT,
  start_time TIMESTAMP(6) NOT NULL,
  end_time TIMESTAMP(6),
  odometer_start NUMERIC(12,2),
  odometer_end NUMERIC(12,2),
  status sc_assets.vehicle_usage_status NOT NULL DEFAULT 'BOOKED',
  available BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT vehicle_usages_vehicle_fk
    FOREIGN KEY (vehicle_id)
    REFERENCES sc_assets.vehicles(id)
    ON DELETE CASCADE,
  CONSTRAINT vehicle_usages_user_fk
    FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id)
    ON DELETE SET NULL,
  CONSTRAINT vehicle_usages_bt_fk
    FOREIGN KEY (business_trip_id)
    REFERENCES sc_attendance.requests(id)
    ON DELETE SET NULL,
  CONSTRAINT vehicle_usages_time_check
    CHECK (
      end_time IS NULL
      OR start_time < end_time
    ),
  CONSTRAINT vehicle_usages_odometer_check
    CHECK (
      odometer_start IS NULL
      OR odometer_end IS NULL
      OR odometer_end >= odometer_start
    )
);

CREATE INDEX IF NOT EXISTS idx_vehicle_usages_vehicle_id ON sc_assets.vehicle_usages(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_vehicle_usages_user_id ON sc_assets.vehicle_usages(user_id);
CREATE INDEX IF NOT EXISTS idx_vehicle_usages_start_time ON sc_assets.vehicle_usages(start_time);
CREATE INDEX IF NOT EXISTS idx_vehicle_usages_business_trip_id ON sc_assets.vehicle_usages(business_trip_id);

CREATE OR REPLACE FUNCTION sc_assets.set_vehicle_usage_status()
RETURNS TRIGGER AS $$
DECLARE
  now_ts TIMESTAMP(6) := NOW();
BEGIN
  IF NEW.start_time IS NULL THEN
    NEW.status := 'BOOKED';
    NEW.available := TRUE;
    RETURN NEW;
  END IF;

  IF NEW.end_time IS NULL THEN
    IF now_ts < NEW.start_time THEN
      NEW.status := 'BOOKED';
      NEW.available := TRUE;
    ELSE
      NEW.status := 'IN_USE';
      NEW.available := FALSE;
    END IF;
  ELSE
    IF now_ts < NEW.start_time THEN
      NEW.status := 'BOOKED';
      NEW.available := TRUE;
    ELSIF now_ts >= NEW.start_time AND now_ts <= NEW.end_time THEN
      NEW.status := 'IN_USE';
      NEW.available := FALSE;
    ELSE
      NEW.status := 'COMPLETED';
      NEW.available := TRUE;
    END IF;
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_trigger
    WHERE tgname = 'trg_vehicle_usages_status'
  ) THEN
    CREATE TRIGGER trg_vehicle_usages_status
      BEFORE INSERT OR UPDATE
      ON sc_assets.vehicle_usages
      FOR EACH ROW
      EXECUTE FUNCTION sc_assets.set_vehicle_usage_status();
  END IF;
END $$;

UPDATE sc_assets.vehicle_usages
SET status = status;

DO $$
DECLARE
  t text;
BEGIN
  FOR t IN
    SELECT unnest(ARRAY[
      'vehicles',
      'vehicle_usages'
    ])
  LOOP
    IF NOT EXISTS (
      SELECT 1 FROM pg_trigger
      WHERE tgname = format('trg_%s_updated', t)
    ) THEN
      EXECUTE format(
        'CREATE TRIGGER trg_%s_updated
           BEFORE UPDATE ON sc_assets.%s
           FOR EACH ROW
           EXECUTE FUNCTION sc_assets.set_updated_at();',
        t,
        t
      );
    END IF;
  END LOOP;
END $$;