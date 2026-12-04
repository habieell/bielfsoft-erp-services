DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'trip_region'
      AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.trip_region AS ENUM ('DOMESTIC', 'INTERNATIONAL');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'trip_expense_category'
      AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.trip_expense_category AS ENUM
      ('ACCOMMODATION', 'TRANSPORT', 'ENTERTAINMENT', 'MEAL', 'OTHER');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'trip_payer_type'
      AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.trip_payer_type AS ENUM
      ('EMPLOYEE', 'COMPANY', 'ADVANCE');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'trip_pay_to'
      AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.trip_pay_to AS ENUM
      ('EMPLOYEE', 'COMPANY', 'VENDOR');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'trip_payment_kind'
      AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.trip_payment_kind AS ENUM
      ('ADVANCE', 'REALIZATION','REIMBURSEMENT', 'SETTLEMENT_RETURN', 'OTHER');
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_details (
  id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id               UUID NOT NULL,
  trip_region              sc_attendance.trip_region NOT NULL DEFAULT 'DOMESTIC',
  trip_destination         VARCHAR(255) NOT NULL,
  requires_company_vehicle BOOLEAN NOT NULL DEFAULT FALSE,
  driver_user_id           UUID,
  transport                VARCHAR(24),
  vehicle_plate            VARCHAR(32),
  note                     TEXT,
  needs_cash_advance       BOOLEAN NOT NULL DEFAULT FALSE,
  cash_advance_amount      NUMERIC(14,2),
  cash_advance_note        TEXT,
  created_at               TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_bt_detail_req
    FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_bt_detail_driver
    FOREIGN KEY (driver_user_id)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT uq_bt_detail_req UNIQUE (request_id)
);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_costs (
  id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id          UUID NOT NULL,
  allowance_total     NUMERIC(14,2),
  lodging_total       NUMERIC(14,2),
  entertainment_total NUMERIC(14,2),
  other_total         NUMERIC(14,2),
  total_nights        INT,
  currency_code       CHAR(3) DEFAULT 'IDR',
  policy_ref          VARCHAR(64),
  approved_by         UUID,
  approved_at         TIMESTAMP(6),
  finance_verified_by UUID,
  finance_verified_at TIMESTAMP(6),
  created_at          TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btc_req
    FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_btc_appr
    FOREIGN KEY (approved_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT fk_btc_fin
    FOREIGN KEY (finance_verified_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT uq_btc_req UNIQUE (request_id)
);

CREATE INDEX IF NOT EXISTS idx_btc_req
  ON sc_attendance.business_trip_costs(request_id);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_advances (
  id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id               UUID NOT NULL,
  requested_by             UUID NOT NULL,
  amount                   NUMERIC(14,2) NOT NULL,
  approved_amount          NUMERIC(14,2),
  realized_amount          NUMERIC(14,2),
  difference_amount        NUMERIC(14,2),
  difference_direction     VARCHAR(16),
  currency_code            CHAR(3) NOT NULL DEFAULT 'IDR',
  reason                   TEXT,
  status                   VARCHAR(16) NOT NULL DEFAULT 'SUBMITTED',
  realization_status       VARCHAR(16) NOT NULL DEFAULT 'PENDING',
  approved_by              UUID,
  approved_at              TIMESTAMP(6),
  finance_verified_by      UUID,
  finance_verified_at      TIMESTAMP(6),
  realization_submitted_at TIMESTAMP(6),
  realization_verified_by  UUID,
  realization_verified_at  TIMESTAMP(6),
  disbursed_at             TIMESTAMP(6),
  payment_method           VARCHAR(32),
  payment_ref              VARCHAR(128),
  created_at               TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btadv_req
    FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_btadv_user
    FOREIGN KEY (requested_by)
    REFERENCES sc_user.users(id) ON DELETE RESTRICT,
  CONSTRAINT fk_btadv_appr
    FOREIGN KEY (approved_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT fk_btadv_fin
    FOREIGN KEY (finance_verified_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT fk_btadv_real_ver
    FOREIGN KEY (realization_verified_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_btadv_req_status
  ON sc_attendance.business_trip_advances(request_id, status);

CREATE INDEX IF NOT EXISTS idx_btadv_req_real_status
  ON sc_attendance.business_trip_advances(request_id, realization_status);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_advance_items (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  advance_id      UUID NOT NULL,
  label           VARCHAR(255) NOT NULL,
  amount          NUMERIC(14,2) NOT NULL,
  approved_amount NUMERIC(14,2),
  realized_amount NUMERIC(14,2),
  created_at      TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btadvitem_adv
    FOREIGN KEY (advance_id)
    REFERENCES sc_attendance.business_trip_advances(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_btadvitem_adv
  ON sc_attendance.business_trip_advance_items(advance_id);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_expenses (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id       UUID NOT NULL,
  expense_category sc_attendance.trip_expense_category NOT NULL,
  expense_amount   NUMERIC(14,2) NOT NULL,
  approved_amount  NUMERIC(14,2),
  currency_code    CHAR(3) DEFAULT 'IDR',
  payer_type       sc_attendance.trip_payer_type NOT NULL,
  pay_to           sc_attendance.trip_pay_to NOT NULL,
  receipt_url      TEXT,
  note             TEXT,
  is_realization   BOOLEAN NOT NULL DEFAULT FALSE,
  tax_amount       NUMERIC(14,2),
  status           VARCHAR(16) DEFAULT 'SUBMITTED',
  paid_at          TIMESTAMP(6),
  paid_by          UUID,
  payment_method   VARCHAR(32),
  payment_ref      VARCHAR(128),
  created_at       TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btexp_req
    FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_btexp_paid_by
    FOREIGN KEY (paid_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_btexp_req_cat
  ON sc_attendance.business_trip_expenses(request_id, expense_category);

CREATE INDEX IF NOT EXISTS idx_btexp_req_is_real
  ON sc_attendance.business_trip_expenses(request_id, is_realization);

CREATE INDEX IF NOT EXISTS idx_btexp_req_status
  ON sc_attendance.business_trip_expenses(request_id, status);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_expense_attachments (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  expense_id UUID NOT NULL,
  url        TEXT,
  filename   VARCHAR(256),
  note       TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btexpatt_exp
    FOREIGN KEY (expense_id)
    REFERENCES sc_attendance.business_trip_expenses(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_btexpatt_exp
  ON sc_attendance.business_trip_expense_attachments(expense_id);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_finance_payments (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id     UUID NOT NULL,
  advance_id     UUID,
  expense_id     UUID,
  kind           sc_attendance.trip_payment_kind NOT NULL,
  pay_to         sc_attendance.trip_pay_to NOT NULL,
  amount         NUMERIC(14,2) NOT NULL,
  currency_code  CHAR(3) NOT NULL DEFAULT 'IDR',
  payment_method VARCHAR(32) NOT NULL,
  payment_date   DATE NOT NULL,
  payment_ref    VARCHAR(128),
  note           TEXT,
  created_by     UUID NOT NULL,
  created_at     TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btpay_req
    FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_btpay_adv
    FOREIGN KEY (advance_id)
    REFERENCES sc_attendance.business_trip_advances(id) ON DELETE SET NULL,
  CONSTRAINT fk_btpay_exp
    FOREIGN KEY (expense_id)
    REFERENCES sc_attendance.business_trip_expenses(id) ON DELETE SET NULL,
  CONSTRAINT fk_btpay_user
    FOREIGN KEY (created_by)
    REFERENCES sc_user.users(id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_btpay_req_kind
  ON sc_attendance.business_trip_finance_payments(request_id, kind);

CREATE INDEX IF NOT EXISTS idx_btpay_req_date
  ON sc_attendance.business_trip_finance_payments(request_id, payment_date);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_finance_payment_attachments (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  payment_id UUID NOT NULL,
  url        TEXT,
  filename   VARCHAR(256),
  note       TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btpayatt_pay
    FOREIGN KEY (payment_id)
    REFERENCES sc_attendance.business_trip_finance_payments(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_btpayatt_pay
  ON sc_attendance.business_trip_finance_payment_attachments(payment_id);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btexp_amount_nonneg'
      AND conrelid = 'sc_attendance.business_trip_expenses'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_expenses
      ADD CONSTRAINT chk_btexp_amount_nonneg
      CHECK (expense_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btexp_tax_nonneg'
      AND conrelid = 'sc_attendance.business_trip_expenses'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_expenses
      ADD CONSTRAINT chk_btexp_tax_nonneg
      CHECK (tax_amount IS NULL OR tax_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btexp_approved_nonneg'
      AND conrelid = 'sc_attendance.business_trip_expenses'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_expenses
      ADD CONSTRAINT chk_btexp_approved_nonneg
      CHECK (approved_amount IS NULL OR approved_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btadv_amount_nonneg'
      AND conrelid = 'sc_attendance.business_trip_advances'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_advances
      ADD CONSTRAINT chk_btadv_amount_nonneg
      CHECK (amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btadv_approved_nonneg'
      AND conrelid = 'sc_attendance.business_trip_advances'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_advances
      ADD CONSTRAINT chk_btadv_approved_nonneg
      CHECK (approved_amount IS NULL OR approved_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btadv_realized_nonneg'
      AND conrelid = 'sc_attendance.business_trip_advances'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_advances
      ADD CONSTRAINT chk_btadv_realized_nonneg
      CHECK (realized_amount IS NULL OR realized_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btadv_diff_nonneg'
      AND conrelid = 'sc_attendance.business_trip_advances'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_advances
      ADD CONSTRAINT chk_btadv_diff_nonneg
      CHECK (difference_amount IS NULL OR difference_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btadvitem_amount_nonneg'
      AND conrelid = 'sc_attendance.business_trip_advance_items'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_advance_items
      ADD CONSTRAINT chk_btadvitem_amount_nonneg
      CHECK (amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btadvitem_approved_nonneg'
      AND conrelid = 'sc_attendance.business_trip_advance_items'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_advance_items
      ADD CONSTRAINT chk_btadvitem_approved_nonneg
      CHECK (approved_amount IS NULL OR approved_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btadvitem_realized_nonneg'
      AND conrelid = 'sc_attendance.business_trip_advance_items'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_advance_items
      ADD CONSTRAINT chk_btadvitem_realized_nonneg
      CHECK (realized_amount IS NULL OR realized_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btpay_amount_nonneg'
      AND conrelid = 'sc_attendance.business_trip_finance_payments'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_finance_payments
      ADD CONSTRAINT chk_btpay_amount_nonneg
      CHECK (amount >= 0);
  END IF;
END $$;