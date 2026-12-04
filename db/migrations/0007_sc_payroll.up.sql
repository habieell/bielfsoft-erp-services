CREATE TABLE IF NOT EXISTS sc_payroll.payroll_rules (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code VARCHAR(64) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  late_deduction_percent NUMERIC(5,2) NOT NULL DEFAULT 1.00,
  absence_deduction_percent NUMERIC(5,2) NOT NULL DEFAULT 2.00,
  early_leave_deduction_percent NUMERIC(5,2) NOT NULL DEFAULT 1.00,
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payroll_rules_code
  ON sc_payroll.payroll_rules(code);

CREATE TABLE IF NOT EXISTS sc_payroll.office_payroll_rule_refs (
  office_id UUID PRIMARY KEY,
  rule_id UUID NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_oprr_office FOREIGN KEY (office_id)
    REFERENCES sc_company.offices(id) ON DELETE CASCADE,
  CONSTRAINT fk_oprr_rule FOREIGN KEY (rule_id)
    REFERENCES sc_payroll.payroll_rules(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS sc_payroll.daily_deduction_types (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id UUID NOT NULL,
  office_id UUID NOT NULL,
  code VARCHAR(64) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  amount_per_day NUMERIC(16,2) NOT NULL,
  currency_code CHAR(3) NOT NULL DEFAULT 'IDR',
  apply_on_working_days_only BOOLEAN NOT NULL DEFAULT TRUE,
  exclude_when_on_leave BOOLEAN NOT NULL DEFAULT TRUE,
  exclude_when_sick BOOLEAN NOT NULL DEFAULT TRUE,
  exclude_when_absent BOOLEAN NOT NULL DEFAULT FALSE,
  include_on_trip BOOLEAN NOT NULL DEFAULT TRUE,
  include_offsite BOOLEAN NOT NULL DEFAULT TRUE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_ddt_company FOREIGN KEY (company_id)
    REFERENCES sc_company.companies(id) ON DELETE CASCADE,
  CONSTRAINT fk_ddt_office FOREIGN KEY (office_id)
    REFERENCES sc_company.offices(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_ddt_company_office
  ON sc_payroll.daily_deduction_types(company_id, office_id);

CREATE TABLE IF NOT EXISTS sc_payroll.daily_deduction_enrollments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  deduction_type_id UUID NOT NULL,
  start_date DATE NOT NULL,
  end_date DATE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_dde_user FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id) ON DELETE CASCADE,
  CONSTRAINT fk_dde_type FOREIGN KEY (deduction_type_id)
    REFERENCES sc_payroll.daily_deduction_types(id) ON DELETE CASCADE,
  CONSTRAINT uq_dde_unique UNIQUE (user_id, deduction_type_id, start_date)
);

CREATE INDEX IF NOT EXISTS idx_dde_user_type
  ON sc_payroll.daily_deduction_enrollments(user_id, deduction_type_id);

CREATE TABLE IF NOT EXISTS sc_payroll.daily_deductions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  deduction_type_id UUID NOT NULL,
  date DATE NOT NULL,
  amount NUMERIC(16,2) NOT NULL,
  currency_code CHAR(3) NOT NULL DEFAULT 'IDR',
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_dd_user FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id) ON DELETE CASCADE,
  CONSTRAINT fk_dd_type FOREIGN KEY (deduction_type_id)
    REFERENCES sc_payroll.daily_deduction_types(id) ON DELETE CASCADE,
  CONSTRAINT uq_dd_unique UNIQUE (user_id, deduction_type_id, date)
);

CREATE INDEX IF NOT EXISTS idx_dd_user_date
  ON sc_payroll.daily_deductions(user_id, date);

CREATE TABLE IF NOT EXISTS sc_payroll.ptkp_rates (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code VARCHAR(10) NOT NULL,
  amount NUMERIC(16,2) NOT NULL,
  year INT NOT NULL,
  valid_from DATE NOT NULL,
  valid_to DATE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_ptkp_code_year UNIQUE (code, year)
);

CREATE INDEX IF NOT EXISTS idx_ptkp_year_code
  ON sc_payroll.ptkp_rates(year, code);

CREATE TABLE IF NOT EXISTS sc_payroll.formulas (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  code VARCHAR(64) NOT NULL UNIQUE,
  name VARCHAR(255) NOT NULL,
  expression TEXT NOT NULL,
  description TEXT,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sc_payroll.component_formulas (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  component_code VARCHAR(64) NOT NULL,
  formula_id UUID NOT NULL,
  basis VARCHAR(32) NOT NULL,
  company_id UUID,
  office_id UUID,
  effective_from DATE,
  effective_to DATE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_cf_formula FOREIGN KEY (formula_id)
    REFERENCES sc_payroll.formulas(id) ON DELETE CASCADE,
  CONSTRAINT fk_cf_company FOREIGN KEY (company_id)
    REFERENCES sc_company.companies(id) ON DELETE CASCADE,
  CONSTRAINT fk_cf_office FOREIGN KEY (office_id)
    REFERENCES sc_company.offices(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_cf_component
  ON sc_payroll.component_formulas(component_code);

CREATE INDEX IF NOT EXISTS idx_cf_company_office
  ON sc_payroll.component_formulas(company_id, office_id);

CREATE TABLE IF NOT EXISTS sc_payroll.payroll_periods (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id UUID NOT NULL,
  code VARCHAR(32) NOT NULL UNIQUE,
  start_date DATE NOT NULL,
  end_date DATE NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'OPEN',
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_pp_company FOREIGN KEY (company_id)
    REFERENCES sc_company.companies(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_pp_company_dates
  ON sc_payroll.payroll_periods(company_id, start_date, end_date);

CREATE TABLE IF NOT EXISTS sc_payroll.payroll_slips (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  period_id UUID NOT NULL,
  user_id UUID NOT NULL,
  contract_id UUID,
  gross_earnings NUMERIC(16,2) NOT NULL DEFAULT 0,
  total_deductions NUMERIC(16,2) NOT NULL DEFAULT 0,
  take_home_pay NUMERIC(16,2) NOT NULL DEFAULT 0,
  status VARCHAR(16) NOT NULL DEFAULT 'DRAFT',
  approved_by UUID,
  approved_at TIMESTAMP(6),
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_ps_period FOREIGN KEY (period_id)
    REFERENCES sc_payroll.payroll_periods(id) ON DELETE CASCADE,
  CONSTRAINT fk_ps_user FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id) ON DELETE CASCADE,
  CONSTRAINT fk_ps_contract FOREIGN KEY (contract_id)
    REFERENCES sc_contract.contracts(id) ON DELETE SET NULL,
  CONSTRAINT fk_ps_approved FOREIGN KEY (approved_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_ps_period_user
  ON sc_payroll.payroll_slips(period_id, user_id);

CREATE INDEX IF NOT EXISTS idx_ps_status
  ON sc_payroll.payroll_slips(status);

CREATE TABLE IF NOT EXISTS sc_payroll.payroll_slip_items (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slip_id UUID NOT NULL,
  component_code VARCHAR(64) NOT NULL,
  component_name_snapshot VARCHAR(255) NOT NULL,
  group_code_snapshot VARCHAR(64),
  display_group_snapshot VARCHAR(64),
  is_addition BOOLEAN NOT NULL,
  amount NUMERIC(16,2) NOT NULL,
  taxable BOOLEAN NOT NULL,
  calc_basis sc_contract.calc_basis,
  sort_order INT NOT NULL DEFAULT 0,
  calc_detail JSONB,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_psi_slip FOREIGN KEY (slip_id)
    REFERENCES sc_payroll.payroll_slips(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_psi_slip
  ON sc_payroll.payroll_slip_items(slip_id);

CREATE INDEX IF NOT EXISTS idx_psi_slip_sort
  ON sc_payroll.payroll_slip_items(slip_id, sort_order);

CREATE OR REPLACE FUNCTION sc_payroll.set_updated_at()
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
    'payroll_rules',
    'office_payroll_rule_refs',
    'daily_deduction_types',
    'daily_deduction_enrollments',
    'daily_deductions',
    'ptkp_rates',
    'formulas',
    'component_formulas',
    'payroll_periods',
    'payroll_slips',
    'payroll_slip_items'
  ]) LOOP
    IF NOT EXISTS (
      SELECT 1 FROM pg_trigger
      WHERE tgname = format('trg_%s_updated', t)
        AND tgrelid = format('sc_payroll.%s', t)::regclass
    ) THEN
      EXECUTE format(
        'CREATE TRIGGER trg_%s_updated
           BEFORE UPDATE ON sc_payroll.%s
           FOR EACH ROW
           EXECUTE FUNCTION sc_payroll.set_updated_at();',
        t, t
      );
    END IF;
  END LOOP;
END $$;