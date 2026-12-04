DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.triggers
    WHERE event_object_schema = 'sc_attendance'
      AND event_object_table = 'attendance_checkouts'
      AND trigger_name = 'trg_checkout_after_checkin'
  ) THEN
    EXECUTE 'DROP TRIGGER trg_checkout_after_checkin ON sc_attendance.attendance_checkouts';
  END IF;

  IF EXISTS (
    SELECT 1 FROM information_schema.triggers
    WHERE event_object_schema = 'sc_attendance'
      AND event_object_table = 'attendance_checkins'
      AND trigger_name = 'trg_checkin_sync_date'
  ) THEN
    EXECUTE 'DROP TRIGGER trg_checkin_sync_date ON sc_attendance.attendance_checkins';
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
    WHERE n.nspname = 'sc_attendance' AND p.proname = 'ensure_checkout_after_checkin'
  ) THEN
    EXECUTE 'DROP FUNCTION sc_attendance.ensure_checkout_after_checkin()';
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
    WHERE n.nspname = 'sc_attendance' AND p.proname = 'sync_date_on_checkin'
  ) THEN
    EXECUTE 'DROP FUNCTION sc_attendance.sync_date_on_checkin()';
  END IF;
END $$;

DROP TABLE IF EXISTS sc_attendance.attendance_checkouts      CASCADE;
DROP TABLE IF EXISTS sc_attendance.attendance_checkins       CASCADE;
DROP TABLE IF EXISTS sc_attendance.attendances               CASCADE;

DROP TABLE IF EXISTS sc_attendance.request_status_history    CASCADE;
DROP TABLE IF EXISTS sc_attendance.request_approvals         CASCADE;
DROP TABLE IF EXISTS sc_attendance.request_attachments       CASCADE;
DROP TABLE IF EXISTS sc_attendance.request_members           CASCADE;
DROP TABLE IF EXISTS sc_attendance.requests                  CASCADE;
DROP TABLE IF EXISTS sc_attendance.request_types             CASCADE;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
    WHERE n.nspname = 'sc_attendance' AND p.proname = 'set_updated_at'
  ) THEN
    EXECUTE 'DROP FUNCTION sc_attendance.set_updated_at()';
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
             WHERE t.typname = 'approval_status' AND n.nspname = 'sc_attendance') THEN
    DROP TYPE sc_attendance.approval_status;
  END IF;

  IF EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
             WHERE t.typname = 'approval_level' AND n.nspname = 'sc_attendance') THEN
    DROP TYPE sc_attendance.approval_level;
  END IF;

  IF EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
             WHERE t.typname = 'request_type' AND n.nspname = 'sc_attendance') THEN
    DROP TYPE sc_attendance.request_type;
  END IF;

  IF EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
             WHERE t.typname = 'day_tag' AND n.nspname = 'sc_attendance') THEN
    DROP TYPE sc_attendance.day_tag;
  END IF;

  IF EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
             WHERE t.typname = 'punch_status' AND n.nspname = 'sc_attendance') THEN
    DROP TYPE sc_attendance.punch_status;
  END IF;

  IF EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
             WHERE t.typname = 'penalty_category' AND n.nspname = 'sc_attendance') THEN
    DROP TYPE sc_attendance.penalty_category;
  END IF;

  IF EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
             WHERE t.typname = 'request_status' AND n.nspname = 'sc_attendance') THEN
    DROP TYPE sc_attendance.request_status;
  END IF;
END $$;