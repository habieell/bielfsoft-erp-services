-- 0021_sc_payroll_pnp_and_payslips.up.sql
-- Migrates PnP (Payroll & Policy) config and payslips from browser localStorage into PostgreSQL
-- with full auditability and RBAC.

CREATE SCHEMA IF NOT EXISTS sc_payroll;

CREATE TABLE IF NOT EXISTS sc_payroll.pnp_settings (
  id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  company_code           VARCHAR(60)  NOT NULL UNIQUE DEFAULT 'DEFAULT',
  bpjs_kes_company_pct   NUMERIC(5,2) NOT NULL DEFAULT 4.00,
  bpjs_kes_employee_pct  NUMERIC(5,2) NOT NULL DEFAULT 1.00,
  bpjs_jht_company_pct   NUMERIC(5,2) NOT NULL DEFAULT 3.70,
  bpjs_jht_employee_pct  NUMERIC(5,2) NOT NULL DEFAULT 2.00,
  bpjs_jp_company_pct    NUMERIC(5,2) NOT NULL DEFAULT 2.00,
  bpjs_jp_employee_pct   NUMERIC(5,2) NOT NULL DEFAULT 1.00,
  pph21_method           VARCHAR(20)  NOT NULL DEFAULT 'TER_2024',
  pph23_service_pct      NUMERIC(5,2) NOT NULL DEFAULT 2.00,
  default_cost_center    VARCHAR(80)  NOT NULL DEFAULT 'HQ-GENERAL',
  updated_by             UUID,
  created_at             TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at             TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

INSERT INTO sc_payroll.pnp_settings (company_code)
VALUES ('DEFAULT')
ON CONFLICT (company_code) DO NOTHING;

CREATE TABLE IF NOT EXISTS sc_payroll.payslips (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  period          CHAR(7)      NOT NULL, -- YYYY-MM
  user_id         UUID         NOT NULL REFERENCES sc_user.users(id) ON DELETE CASCADE,
  ptkp_status     VARCHAR(10)  NOT NULL DEFAULT 'TK/0',
  gross_salary    BIGINT       NOT NULL DEFAULT 0 CHECK (gross_salary >= 0),
  bpjs_company    BIGINT       NOT NULL DEFAULT 0 CHECK (bpjs_company >= 0),
  bpjs_employee   BIGINT       NOT NULL DEFAULT 0 CHECK (bpjs_employee >= 0),
  pph21_tax       BIGINT       NOT NULL DEFAULT 0 CHECK (pph21_tax >= 0),
  net_take_home   BIGINT       NOT NULL DEFAULT 0 CHECK (net_take_home >= 0),
  status          VARCHAR(20)  NOT NULL DEFAULT 'DRAFT'
                  CHECK (status IN ('DRAFT', 'APPROVED', 'PAID')),
  journal_batch_id UUID        REFERENCES sc_payroll.journal_batches(id) ON DELETE SET NULL,
  created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_payslip_period_user UNIQUE (period, user_id)
);

CREATE INDEX IF NOT EXISTS idx_payslips_period_status ON sc_payroll.payslips(period, status);
