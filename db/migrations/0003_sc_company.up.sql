CREATE SCHEMA IF NOT EXISTS sc_company;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'company_status'
      AND n.nspname = 'sc_company'
  ) THEN
    CREATE TYPE sc_company.company_status AS ENUM ('active','inactive','suspended','archived');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'office_type'
      AND n.nspname = 'sc_company'
  ) THEN
    CREATE TYPE sc_company.office_type AS ENUM ('head_office','branch');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'weekday'
      AND n.nspname = 'sc_company'
  ) THEN
    CREATE TYPE sc_company.weekday AS ENUM ('MON','TUE','WED','THU','FRI','SAT','SUN');
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_company.companies (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(255) NOT NULL UNIQUE,
  description TEXT,
  foundation_year INT,
  website_url TEXT,
  logo_url TEXT,
  industry VARCHAR(100),
  owner_id UUID,
  status sc_company.company_status NOT NULL DEFAULT 'active',
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT companies_foundation_year_check
    CHECK (
      foundation_year IS NULL
      OR (
        foundation_year >= 1800
        AND foundation_year <= EXTRACT(YEAR FROM NOW())::INT
      )
    )
);

ALTER TABLE sc_company.companies
  ADD COLUMN IF NOT EXISTS owner_id UUID;

CREATE INDEX IF NOT EXISTS idx_companies_owner_id
  ON sc_company.companies(owner_id);

CREATE TABLE IF NOT EXISTS sc_company.offices (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id UUID NOT NULL,
  name VARCHAR(255) NOT NULL,
  office_type sc_company.office_type NOT NULL DEFAULT 'branch',
  phone_number VARCHAR(20),
  email VARCHAR(255),
  hr_id UUID,
  finance_id UUID,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_office_company
    FOREIGN KEY (company_id)
    REFERENCES sc_company.companies(id)
    ON DELETE CASCADE,
  CONSTRAINT offices_company_id_name_unique UNIQUE (company_id, name)
);

CREATE INDEX IF NOT EXISTS idx_offices_hr_id ON sc_company.offices(hr_id);
CREATE INDEX IF NOT EXISTS idx_offices_finance_id ON sc_company.offices(finance_id);
CREATE INDEX IF NOT EXISTS idx_offices_company_id ON sc_company.offices(company_id);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM   pg_class c
    JOIN   pg_namespace n ON n.oid = c.relnamespace
    WHERE  c.relkind = 'i'
      AND  c.relname = 'uq_office_head_per_company'
      AND  n.nspname = 'sc_company'
  ) THEN
    CREATE UNIQUE INDEX uq_office_head_per_company
      ON sc_company.offices(company_id)
      WHERE office_type = 'head_office'::sc_company.office_type;
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_company.office_addresses (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  office_id UUID NOT NULL UNIQUE,
  street VARCHAR(255),
  rt VARCHAR(8),
  rw VARCHAR(8),
  village VARCHAR(100),
  sub_district VARCHAR(100),
  city VARCHAR(100),
  province VARCHAR(100),
  country VARCHAR(100),
  postal_code VARCHAR(20),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_officeaddr_office
    FOREIGN KEY (office_id)
    REFERENCES sc_company.offices(id)
    ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS sc_company.position_levels (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(50) NOT NULL UNIQUE,
  description TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sc_company.work_schedules (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(255) NOT NULL UNIQUE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sc_company.work_schedules_days (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  work_schedules_id UUID NOT NULL,
  weekday sc_company.weekday NOT NULL,
  start_time TIME,
  end_time TIME,
  max_late_minutes INT NOT NULL DEFAULT 0,
  extend_minutes INT NOT NULL DEFAULT 0,
  late_deduction_percent NUMERIC(5,2) NOT NULL DEFAULT 1.00,
  absence_deduction_percent NUMERIC(5,2) NOT NULL DEFAULT 2.00,
  early_leave_deduction_percent NUMERIC(5,2) NOT NULL DEFAULT 1.00,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_wsd_ws
    FOREIGN KEY (work_schedules_id)
    REFERENCES sc_company.work_schedules(id)
    ON DELETE CASCADE,
  CONSTRAINT work_schedules_days_sched_weekday_unique
    UNIQUE (work_schedules_id, weekday),
  CONSTRAINT work_schedules_days_percent_check CHECK (
    late_deduction_percent BETWEEN 0 AND 100
    AND absence_deduction_percent BETWEEN 0 AND 100
    AND early_leave_deduction_percent BETWEEN 0 AND 100
  ),
  CONSTRAINT work_schedules_days_time_check CHECK (
    start_time IS NULL
    OR end_time IS NULL
    OR start_time < end_time
  )
);

CREATE TABLE IF NOT EXISTS sc_company.departments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  office_id UUID NOT NULL,
  name VARCHAR(255) NOT NULL,
  supervisor_id UUID,
  manager_id UUID,
  director_id UUID,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_dept_office
    FOREIGN KEY (office_id)
    REFERENCES sc_company.offices(id)
    ON DELETE CASCADE,
  CONSTRAINT departments_office_id_name_unique
    UNIQUE (office_id, name)
);

CREATE INDEX IF NOT EXISTS idx_departments_supervisor_id ON sc_company.departments(supervisor_id);
CREATE INDEX IF NOT EXISTS idx_departments_manager_id ON sc_company.departments(manager_id);
CREATE INDEX IF NOT EXISTS idx_departments_director_id ON sc_company.departments(director_id);
CREATE INDEX IF NOT EXISTS idx_departments_office_id ON sc_company.departments(office_id);

CREATE TABLE IF NOT EXISTS sc_company.positions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  department_id UUID NOT NULL,
  position_level_id UUID NOT NULL,
  name VARCHAR(255) NOT NULL,
  description TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_pos_dept
    FOREIGN KEY (department_id)
    REFERENCES sc_company.departments(id)
    ON DELETE CASCADE,
  CONSTRAINT fk_pos_level
    FOREIGN KEY (position_level_id)
    REFERENCES sc_company.position_levels(id)
    ON DELETE RESTRICT,
  CONSTRAINT positions_department_id_name_unique
    UNIQUE (department_id, name)
);

CREATE INDEX IF NOT EXISTS idx_positions_department_id ON sc_company.positions(department_id);
CREATE INDEX IF NOT EXISTS idx_positions_position_level_id ON sc_company.positions(position_level_id);

CREATE TABLE IF NOT EXISTS sc_company.jobdesk (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  position_id UUID NOT NULL,
  task TEXT NOT NULL,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_jobdesk_position
    FOREIGN KEY (position_id)
    REFERENCES sc_company.positions(id)
    ON DELETE CASCADE,
  CONSTRAINT uq_jobdesk_position_task UNIQUE (position_id, task)
);

CREATE INDEX IF NOT EXISTS idx_jobdesk_position ON sc_company.jobdesk(position_id);

CREATE OR REPLACE FUNCTION sc_company.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE
  t text;
BEGIN
  FOR t IN
    SELECT unnest(ARRAY[
      'companies',
      'offices',
      'office_addresses',
      'departments',
      'position_levels',
      'work_schedules',
      'work_schedules_days',
      'positions',
      'jobdesk'
    ])
  LOOP
    IF NOT EXISTS (
      SELECT 1 FROM pg_trigger
      WHERE tgname = format('trg_%s_updated', t)
    ) THEN
      EXECUTE format(
        'CREATE TRIGGER trg_%s_updated
           BEFORE UPDATE ON sc_company.%s
           FOR EACH ROW
           EXECUTE FUNCTION sc_company.set_updated_at();',
        t,
        t
      );
    END IF;
  END LOOP;
END $$;