DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_trigger
    WHERE tgname = 'trg_annual_leave_balances_updated'
      AND tgrelid = 'sc_attendance.annual_leave_balances'::regclass
  ) THEN
    DROP TRIGGER trg_annual_leave_balances_updated ON sc_attendance.annual_leave_balances;
  END IF;
END $$;

DROP TABLE IF EXISTS sc_attendance.annual_leave_balances CASCADE;