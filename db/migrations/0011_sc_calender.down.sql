DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM pg_trigger
    WHERE tgname = 'trg_calendar_days_updated'
      AND tgrelid = 'sc_calendar.days'::regclass
  ) THEN
    DROP TRIGGER trg_calendar_days_updated ON sc_calendar.days;
  END IF;
END $$;

DROP FUNCTION IF EXISTS sc_calendar.set_updated_at();
DROP TABLE IF EXISTS sc_calendar.days CASCADE;
DROP SCHEMA IF EXISTS sc_calendar CASCADE;