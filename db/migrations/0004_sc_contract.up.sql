DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'calc_basis' AND n.nspname = 'sc_contract'
  ) THEN
    EXECUTE $sql$CREATE TYPE sc_contract.calc_basis AS ENUM ('MONTHLY','DAILY','ONCE')$sql$;
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'contract_status' AND n.nspname = 'sc_contract'
  ) THEN
    EXECUTE $sql$CREATE TYPE sc_contract.contract_status AS ENUM ('ACTIVE','INACTIVE','ENDED')$sql$;
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_contract.contracts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  company_id UUID NOT NULL,
  office_id UUID NOT NULL,
  department_id UUID,
  position_id UUID,
  attendance_mode VARCHAR(16) NOT NULL DEFAULT 'SCHEDULED',
  work_schedules_id UUID,
  target_work_minutes INT,
  has_annual_leave BOOLEAN NOT NULL DEFAULT TRUE,
  start_date DATE NOT NULL,
  end_date DATE,
  status sc_contract.contract_status NOT NULL DEFAULT 'ACTIVE',
  bank_name VARCHAR(100),
  bank_account_no VARCHAR(100),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW()
);


DO $$
BEGIN
  EXECUTE $sql$
    UPDATE sc_contract.contracts
    SET target_work_minutes = 6000
    WHERE attendance_mode = 'FLEXIBLE'
      AND target_work_minutes IS NULL
  $sql$;

  EXECUTE $sql$
    UPDATE sc_contract.contracts
    SET work_schedules_id = NULL
    WHERE attendance_mode = 'FLEXIBLE'
      AND work_schedules_id IS NOT NULL
  $sql$;

  EXECUTE $sql$
    UPDATE sc_contract.contracts
    SET target_work_minutes = NULL
    WHERE attendance_mode = 'SCHEDULED'
      AND target_work_minutes IS NOT NULL
  $sql$;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_ct_attendance_mode'
      AND conrelid = 'sc_contract.contracts'::regclass
  ) THEN
    EXECUTE $sql$ALTER TABLE sc_contract.contracts DROP CONSTRAINT chk_ct_attendance_mode$sql$;
  END IF;

  EXECUTE $sql$
    ALTER TABLE sc_contract.contracts
    ADD CONSTRAINT chk_ct_attendance_mode
    CHECK (attendance_mode IN ('SCHEDULED','FLEXIBLE'))
  $sql$;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_ct_target_work_minutes'
      AND conrelid = 'sc_contract.contracts'::regclass
  ) THEN
    EXECUTE $sql$ALTER TABLE sc_contract.contracts DROP CONSTRAINT chk_ct_target_work_minutes$sql$;
  END IF;

  EXECUTE $sql$
    ALTER TABLE sc_contract.contracts
    ADD CONSTRAINT chk_ct_target_work_minutes
    CHECK (target_work_minutes IS NULL OR target_work_minutes > 0)
  $sql$;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_ct_attendance_rules'
      AND conrelid = 'sc_contract.contracts'::regclass
  ) THEN
    EXECUTE $sql$ALTER TABLE sc_contract.contracts DROP CONSTRAINT chk_ct_attendance_rules$sql$;
  END IF;

  EXECUTE $sql$
    ALTER TABLE sc_contract.contracts
    ADD CONSTRAINT chk_ct_attendance_rules
    CHECK (
      (attendance_mode = 'SCHEDULED'
        AND work_schedules_id IS NOT NULL
        AND target_work_minutes IS NULL)
      OR
      (attendance_mode = 'FLEXIBLE'
        AND work_schedules_id IS NULL
        AND target_work_minutes IS NOT NULL
        AND target_work_minutes > 0)
    )
  $sql$;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'fk_ct_comp'
      AND conrelid = 'sc_contract.contracts'::regclass
  ) THEN
    EXECUTE $sql$
      ALTER TABLE sc_contract.contracts
      ADD CONSTRAINT fk_ct_comp
      FOREIGN KEY (company_id) REFERENCES sc_company.companies(id) ON DELETE RESTRICT
    $sql$;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'fk_ct_off'
      AND conrelid = 'sc_contract.contracts'::regclass
  ) THEN
    EXECUTE $sql$
      ALTER TABLE sc_contract.contracts
      ADD CONSTRAINT fk_ct_off
      FOREIGN KEY (office_id) REFERENCES sc_company.offices(id) ON DELETE RESTRICT
    $sql$;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'fk_ct_dept'
      AND conrelid = 'sc_contract.contracts'::regclass
  ) THEN
    EXECUTE $sql$
      ALTER TABLE sc_contract.contracts
      ADD CONSTRAINT fk_ct_dept
      FOREIGN KEY (department_id) REFERENCES sc_company.departments(id) ON DELETE SET NULL
    $sql$;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'fk_ct_pos'
      AND conrelid = 'sc_contract.contracts'::regclass
  ) THEN
    EXECUTE $sql$
      ALTER TABLE sc_contract.contracts
      ADD CONSTRAINT fk_ct_pos
      FOREIGN KEY (position_id) REFERENCES sc_company.positions(id) ON DELETE SET NULL
    $sql$;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'fk_ct_ws'
      AND conrelid = 'sc_contract.contracts'::regclass
  ) THEN
    EXECUTE $sql$
      ALTER TABLE sc_contract.contracts
      ADD CONSTRAINT fk_ct_ws
      FOREIGN KEY (work_schedules_id) REFERENCES sc_company.work_schedules(id) ON DELETE SET NULL
    $sql$;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_contracts_user_status
  ON sc_contract.contracts(user_id, status);

CREATE TABLE IF NOT EXISTS sc_contract.contract_component_types (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code VARCHAR(64) NOT NULL,
  name VARCHAR(255) NOT NULL,
  group_code VARCHAR(64),
  display_group VARCHAR(64),
  display_order INT NOT NULL DEFAULT 0,
  default_amount NUMERIC(16,2),
  currency_code CHAR(3) NOT NULL DEFAULT 'IDR',
  calc_basis sc_contract.calc_basis NOT NULL,
  is_addition BOOLEAN NOT NULL DEFAULT TRUE,
  taxable BOOLEAN NOT NULL DEFAULT TRUE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_contract_component_types_code UNIQUE (code)
);

CREATE INDEX IF NOT EXISTS idx_contract_component_types_group_order
  ON sc_contract.contract_component_types(group_code, display_order);

CREATE TABLE IF NOT EXISTS sc_contract.contract_components (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  contract_id UUID NOT NULL,
  component_type_id UUID NOT NULL,
  amount NUMERIC(16,2) NOT NULL,
  currency_code CHAR(3) NOT NULL DEFAULT 'IDR',
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_cc_contract FOREIGN KEY (contract_id)
    REFERENCES sc_contract.contracts(id)
    ON DELETE CASCADE,
  CONSTRAINT fk_cc_component_type FOREIGN KEY (component_type_id)
    REFERENCES sc_contract.contract_component_types(id)
    ON DELETE RESTRICT,
  CONSTRAINT uq_cc_contract_component UNIQUE (contract_id, component_type_id)
);

CREATE INDEX IF NOT EXISTS idx_cc_contract
  ON sc_contract.contract_components(contract_id);

CREATE INDEX IF NOT EXISTS idx_cc_component_type
  ON sc_contract.contract_components(component_type_id);

CREATE OR REPLACE FUNCTION sc_contract.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY[
    'contracts',
    'contract_component_types',
    'contract_components'
  ])
  LOOP
    IF NOT EXISTS (
      SELECT 1 FROM pg_trigger
      WHERE tgname = format('trg_%s_updated', t)
        AND tgrelid = format('sc_contract.%s', t)::regclass
    ) THEN
      EXECUTE format(
        'CREATE TRIGGER trg_%s_updated
           BEFORE UPDATE ON sc_contract.%s
           FOR EACH ROW
           EXECUTE FUNCTION sc_contract.set_updated_at();',
        t, t
      );
    END IF;
  END LOOP;
END $$;