DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.schemata
    WHERE schema_name = 'sc_log'
  ) THEN
    EXECUTE 'CREATE SCHEMA sc_log';
  END IF;
END $$;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'log_action'
      AND n.nspname = 'sc_log'
  ) THEN
    CREATE TYPE sc_log.log_action AS ENUM (
      'LOGIN',
      'LOGOUT',
      'CREATE',
      'UPDATE',
      'DELETE',
      'SUBMIT',
      'APPROVE',
      'REJECT',
      'CANCEL',
      'CHECKIN',
      'CHECKOUT'
    );
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'log_category'
      AND n.nspname = 'sc_log'
  ) THEN
    CREATE TYPE sc_log.log_category AS ENUM (
      'AUTH',
      'ATTENDANCE',
      'LEAVE',
      'PERMIT',
      'BUSINESS_TRIP',
      'PAYROLL',
      'ASSET',
      'USER',
      'COMPANY',
      'CONTRACT',
      'OTHER'
    );
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_log.activity_logs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  company_id UUID,
  office_id UUID,
  department_id UUID,
  position_id UUID,
  action sc_log.log_action NOT NULL,
  category sc_log.log_category NOT NULL,
  http_method VARCHAR(10) NOT NULL,
  route_path TEXT NOT NULL,
  entity_schema TEXT,
  entity_table TEXT,
  entity_id UUID,
  entity_code TEXT,
  description TEXT NOT NULL,
  detail JSONB,
  ip_address INET,
  user_agent TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_activity_logs_user
    FOREIGN KEY (user_id) REFERENCES sc_user.users(id) ON DELETE CASCADE,
  CONSTRAINT fk_activity_logs_company
    FOREIGN KEY (company_id) REFERENCES sc_company.companies(id) ON DELETE SET NULL,
  CONSTRAINT fk_activity_logs_office
    FOREIGN KEY (office_id) REFERENCES sc_company.offices(id) ON DELETE SET NULL,
  CONSTRAINT fk_activity_logs_department
    FOREIGN KEY (department_id) REFERENCES sc_company.departments(id) ON DELETE SET NULL,
  CONSTRAINT fk_activity_logs_position
    FOREIGN KEY (position_id) REFERENCES sc_company.positions(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_activity_logs_user_created_at
  ON sc_log.activity_logs(user_id, created_at);

CREATE INDEX IF NOT EXISTS idx_activity_logs_created_at
  ON sc_log.activity_logs(created_at);

CREATE INDEX IF NOT EXISTS idx_activity_logs_category_action
  ON sc_log.activity_logs(category, action);

CREATE INDEX IF NOT EXISTS idx_activity_logs_company_office_dept_pos
  ON sc_log.activity_logs(company_id, office_id, department_id, position_id);