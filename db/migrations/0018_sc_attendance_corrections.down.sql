DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM pg_trigger tg
    JOIN pg_class c ON c.oid = tg.tgrelid
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE tg.tgname = 'trg_attendance_corrections_updated'
      AND n.nspname = 'sc_attendance'
      AND c.relname = 'attendance_corrections'
  ) THEN
    DROP TRIGGER trg_attendance_corrections_updated ON sc_attendance.attendance_corrections;
  END IF;
END $$;

DROP TABLE IF EXISTS sc_attendance.attendance_correction_attachments CASCADE;
DROP TABLE IF EXISTS sc_attendance.attendance_corrections CASCADE;

ALTER TABLE sc_attendance.attendances
  DROP CONSTRAINT IF EXISTS fk_att_correction_request,
  DROP CONSTRAINT IF EXISTS fk_att_correction_approved_by,
  DROP COLUMN IF EXISTS correction_request_id,
  DROP COLUMN IF EXISTS is_corrected,
  DROP COLUMN IF EXISTS correction_approved_at,
  DROP COLUMN IF EXISTS correction_approved_by;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'attendance_correction_status'
      AND n.nspname = 'sc_attendance'
  ) THEN
    DROP TYPE sc_attendance.attendance_correction_status;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'attendance_correction_type'
      AND n.nspname = 'sc_attendance'
  ) THEN
    DROP TYPE sc_attendance.attendance_correction_type;
  END IF;
END $$;