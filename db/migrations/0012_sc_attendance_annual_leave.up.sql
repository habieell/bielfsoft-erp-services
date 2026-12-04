CREATE TABLE IF NOT EXISTS sc_attendance.annual_leave_balances (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  year INT NOT NULL,
  valid_from DATE NOT NULL,
  valid_until DATE NOT NULL,
  quota_days INT NOT NULL DEFAULT 0,
  remaining_days INT NOT NULL DEFAULT 0,
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_alb_user FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id) ON DELETE CASCADE,
  CONSTRAINT uq_alb_user_year_period UNIQUE (user_id, year, valid_from, valid_until),
  CONSTRAINT chk_alb_quota_nonneg CHECK (quota_days >= 0),
  CONSTRAINT chk_alb_remaining_nonneg CHECK (remaining_days >= 0),
  CONSTRAINT chk_alb_remaining_le_quota CHECK (remaining_days <= quota_days),
  CONSTRAINT chk_alb_valid_range CHECK (
    valid_from <= valid_until
    AND EXTRACT(YEAR FROM valid_from) = year
  )
);

CREATE INDEX IF NOT EXISTS idx_alb_user_year
  ON sc_attendance.annual_leave_balances(user_id, year);

CREATE INDEX IF NOT EXISTS idx_alb_valid_range
  ON sc_attendance.annual_leave_balances(user_id, valid_from, valid_until);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_trigger
    WHERE tgname = 'trg_annual_leave_balances_updated'
      AND tgrelid = 'sc_attendance.annual_leave_balances'::regclass
  ) THEN
    CREATE TRIGGER trg_annual_leave_balances_updated
      BEFORE UPDATE ON sc_attendance.annual_leave_balances
      FOR EACH ROW
      EXECUTE FUNCTION sc_attendance.set_updated_at();
  END IF;
END $$;