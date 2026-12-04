

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_reimbursements (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id        UUID NOT NULL,
  total_amount      NUMERIC(14,2) NOT NULL,
  approved_amount   NUMERIC(14,2),
  currency_code     CHAR(3) NOT NULL DEFAULT 'IDR',
  pay_to            sc_attendance.trip_pay_to NOT NULL DEFAULT 'EMPLOYEE',
  note              TEXT,
  status            VARCHAR(16) NOT NULL DEFAULT 'PENDING', -- PENDING|APPROVED|REJECTED|PAID
  created_by        UUID NOT NULL,
  approved_by       UUID,
  approved_at       TIMESTAMP(6),
  finance_verified_by UUID,
  finance_verified_at TIMESTAMP(6),
  paid_at           TIMESTAMP(6),
  paid_by           UUID,
  payment_method    VARCHAR(32),
  payment_ref       VARCHAR(128),
  created_at        TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btreimb_req
    FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_btreimb_created
    FOREIGN KEY (created_by)
    REFERENCES sc_user.users(id) ON DELETE RESTRICT,
  CONSTRAINT fk_btreimb_approved
    FOREIGN KEY (approved_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT fk_btreimb_finance
    FOREIGN KEY (finance_verified_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT fk_btreimb_paid
    FOREIGN KEY (paid_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT uq_btreimb_req UNIQUE (request_id)
);

CREATE INDEX IF NOT EXISTS idx_btreimb_req_status
  ON sc_attendance.business_trip_reimbursements(request_id, status);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_reimbursement_items (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  reimbursement_id UUID NOT NULL,
  label            VARCHAR(255) NOT NULL,
  amount           NUMERIC(14,2) NOT NULL,
  approved_amount  NUMERIC(14,2),
  created_at       TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btreimbitem_reimb
    FOREIGN KEY (reimbursement_id)
    REFERENCES sc_attendance.business_trip_reimbursements(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_btreimbitem_reimb
  ON sc_attendance.business_trip_reimbursement_items(reimbursement_id);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_reimbursement_attachments (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  reimbursement_id UUID NOT NULL,
  url              TEXT,
  filename         VARCHAR(256),
  note             TEXT,
  created_at       TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btreimbatt_reimb
    FOREIGN KEY (reimbursement_id)
    REFERENCES sc_attendance.business_trip_reimbursements(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_btreimbatt_reimb
  ON sc_attendance.business_trip_reimbursement_attachments(reimbursement_id);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btreimb_total_nonneg'
      AND conrelid = 'sc_attendance.business_trip_reimbursements'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_reimbursements
      ADD CONSTRAINT chk_btreimb_total_nonneg
      CHECK (total_amount >= 0);
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'chk_btreimbitem_amount_nonneg'
      AND conrelid = 'sc_attendance.business_trip_reimbursement_items'::regclass
  ) THEN
    ALTER TABLE sc_attendance.business_trip_reimbursement_items
      ADD CONSTRAINT chk_btreimbitem_amount_nonneg
      CHECK (amount >= 0);
  END IF;
END $$;

ALTER TABLE sc_attendance.business_trip_reimbursements
ADD COLUMN requested_by uuid NOT NULL REFERENCES sc_user.users(id);