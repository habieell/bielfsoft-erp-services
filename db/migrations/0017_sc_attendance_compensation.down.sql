DROP INDEX IF EXISTS sc_attendance.idx_att_comp_comp_date;

ALTER TABLE sc_attendance.attendances
  DROP CONSTRAINT IF EXISTS fk_att_comp_comp_date;

ALTER TABLE sc_attendance.attendances
  DROP COLUMN IF EXISTS compensation_comp_date_id;

DROP TABLE IF EXISTS sc_attendance.compensation_event_comp_dates CASCADE;
DROP TABLE IF EXISTS sc_attendance.compensation_event_member_dates CASCADE;
DROP TABLE IF EXISTS sc_attendance.compensation_event_members CASCADE;
DROP TABLE IF EXISTS sc_attendance.compensation_event_dates CASCADE;
DROP TABLE IF EXISTS sc_attendance.compensation_events CASCADE;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'compensation_event_status'
      AND n.nspname = 'sc_attendance'
  ) THEN
    DROP TYPE sc_attendance.compensation_event_status;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'compensation_basis'
      AND n.nspname = 'sc_attendance'
  ) THEN
    DROP TYPE sc_attendance.compensation_basis;
  END IF;
END $$;