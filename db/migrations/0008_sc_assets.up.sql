CREATE SCHEMA IF NOT EXISTS sc_assets;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'asset_condition' AND n.nspname = 'sc_assets'
  ) THEN
    CREATE TYPE sc_assets.asset_condition AS ENUM ('GOOD','MINOR_DAMAGE','DAMAGED','UNDER_REPAIR');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'asset_tracking_mode' AND n.nspname = 'sc_assets'
  ) THEN
    CREATE TYPE sc_assets.asset_tracking_mode AS ENUM ('PER_UNIT','BULK');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'asset_assignment_status' AND n.nspname = 'sc_assets'
  ) THEN
    CREATE TYPE sc_assets.asset_assignment_status AS ENUM ('ACTIVE','RETURNED','CANCELED');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'asset_file_type' AND n.nspname = 'sc_assets'
  ) THEN
    CREATE TYPE sc_assets.asset_file_type AS ENUM ('INVOICE','WARRANTY','HANDOVER_FORM','PHOTO','OTHER');
  END IF;
END $$;

DROP TABLE IF EXISTS sc_assets.asset_logs CASCADE;
DROP TABLE IF EXISTS sc_assets.asset_files CASCADE;
DROP TABLE IF EXISTS sc_assets.asset_assignments CASCADE;
DROP TABLE IF EXISTS sc_assets.assets CASCADE;
DROP TABLE IF EXISTS sc_assets.asset_categories CASCADE;

CREATE TABLE IF NOT EXISTS sc_assets.asset_categories (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id UUID NOT NULL,
  office_id UUID NOT NULL,
  name VARCHAR(100) NOT NULL,
  description TEXT,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_assetcat_company FOREIGN KEY (company_id) REFERENCES sc_company.companies(id) ON DELETE CASCADE,
  CONSTRAINT fk_assetcat_office FOREIGN KEY (office_id) REFERENCES sc_company.offices(id) ON DELETE CASCADE,
  CONSTRAINT uq_assetcat_company_office_name UNIQUE (company_id, office_id, name)
);

CREATE INDEX IF NOT EXISTS idx_assetcat_company_office
  ON sc_assets.asset_categories(company_id, office_id);

CREATE INDEX IF NOT EXISTS idx_assetcat_active
  ON sc_assets.asset_categories(is_active, created_at);

CREATE TABLE IF NOT EXISTS sc_assets.assets (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  category_id UUID NOT NULL,
  tracking_mode sc_assets.asset_tracking_mode NOT NULL DEFAULT 'PER_UNIT',
  asset_code VARCHAR(50) NOT NULL UNIQUE,
  serial_number VARCHAR(150),
  name VARCHAR(255) NOT NULL,
  brand VARCHAR(100),
  model VARCHAR(100),
  description TEXT,
  condition sc_assets.asset_condition NOT NULL DEFAULT 'GOOD',
  quantity_total INT NOT NULL DEFAULT 1,
  purchase_date DATE,
  purchase_price NUMERIC(16,2),
  currency_code CHAR(3) NOT NULL DEFAULT 'IDR',
  warranty_expiry DATE,
  supplier_name VARCHAR(255),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_asset_category FOREIGN KEY (category_id) REFERENCES sc_assets.asset_categories(id) ON DELETE RESTRICT,
  CONSTRAINT chk_asset_quantity_total CHECK (quantity_total > 0),
  CONSTRAINT chk_asset_currency_code CHECK (char_length(currency_code) = 3),
  CONSTRAINT uq_asset_serial_number UNIQUE (serial_number)
);

CREATE INDEX IF NOT EXISTS idx_assets_category
  ON sc_assets.assets(category_id);

CREATE INDEX IF NOT EXISTS idx_assets_condition
  ON sc_assets.assets(condition);

CREATE INDEX IF NOT EXISTS idx_assets_created_id
  ON sc_assets.assets(created_at, id);

CREATE TABLE IF NOT EXISTS sc_assets.asset_assignments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  asset_id UUID NOT NULL,
  assignee_user_id UUID,
  assigned_place VARCHAR(255),
  assigned_date DATE NOT NULL,
  expected_return_date DATE,
  returned_date DATE,
  quantity INT NOT NULL DEFAULT 1,
  condition_on_assign sc_assets.asset_condition,
  condition_on_return sc_assets.asset_condition,
  status sc_assets.asset_assignment_status NOT NULL DEFAULT 'ACTIVE',
  notes TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_assetassn_asset FOREIGN KEY (asset_id) REFERENCES sc_assets.assets(id) ON DELETE CASCADE,
  CONSTRAINT fk_assetassn_user FOREIGN KEY (assignee_user_id) REFERENCES sc_user.users(id) ON DELETE RESTRICT,
  CONSTRAINT chk_assetassn_target CHECK (
    assignee_user_id IS NOT NULL
    OR NULLIF(BTRIM(COALESCE(assigned_place, '')), '') IS NOT NULL
  ),
  CONSTRAINT chk_assetassn_quantity CHECK (quantity > 0),
  CONSTRAINT chk_assetassn_dates CHECK (
    expected_return_date IS NULL
    OR expected_return_date >= assigned_date
  ),
  CONSTRAINT chk_assetassn_returned_date CHECK (
    returned_date IS NULL
    OR returned_date >= assigned_date
  )
);

CREATE INDEX IF NOT EXISTS idx_assetassn_asset_status
  ON sc_assets.asset_assignments(asset_id, status, assigned_date);

CREATE INDEX IF NOT EXISTS idx_assetassn_user_status
  ON sc_assets.asset_assignments(assignee_user_id, status);

CREATE INDEX IF NOT EXISTS idx_assetassn_place_status
  ON sc_assets.asset_assignments(assigned_place, status);

CREATE TABLE IF NOT EXISTS sc_assets.asset_files (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  asset_id UUID NOT NULL,
  file_type sc_assets.asset_file_type NOT NULL,
  file_name VARCHAR(255) NOT NULL,
  file_url TEXT NOT NULL,
  description TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_assetfile_asset FOREIGN KEY (asset_id) REFERENCES sc_assets.assets(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_assetfile_asset_type
  ON sc_assets.asset_files(asset_id, file_type);

CREATE INDEX IF NOT EXISTS idx_assetfile_created_id
  ON sc_assets.asset_files(created_at, id);

CREATE OR REPLACE FUNCTION sc_assets.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE r record;
BEGIN
  FOR r IN
    SELECT * FROM (VALUES
      ('asset_categories','trg_asset_categories_updated'),
      ('assets','trg_assets_updated'),
      ('asset_assignments','trg_asset_assignments_updated'),
      ('asset_files','trg_asset_files_updated')
    ) AS t(tbl, trg)
  LOOP
    IF NOT EXISTS (
      SELECT 1
      FROM pg_trigger tg
      JOIN pg_class c ON c.oid = tg.tgrelid
      JOIN pg_namespace n ON n.oid = c.relnamespace
      WHERE tg.tgname = r.trg
        AND n.nspname = 'sc_assets'
        AND c.relname = r.tbl
    ) THEN
      EXECUTE format(
        'CREATE TRIGGER %I BEFORE UPDATE ON sc_assets.%I FOR EACH ROW EXECUTE FUNCTION sc_assets.set_updated_at();',
        r.trg, r.tbl
      );
    END IF;
  END LOOP;
END $$;