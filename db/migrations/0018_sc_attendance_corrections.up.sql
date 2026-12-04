DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'attendance_correction_type' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.attendance_correction_type AS ENUM ('LATE', 'ABSENT');
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'attendance_correction_status' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.attendance_correction_status AS ENUM ('SUBMITTED', 'APPROVED', 'REJECTED');
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_attendance.attendance_corrections (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id          UUID NOT NULL,
  attendance_id    UUID,
  correction_type  sc_attendance.attendance_correction_type NOT NULL,
  correction_date  DATE NOT NULL,
  note             TEXT,
  status           sc_attendance.attendance_correction_status NOT NULL DEFAULT 'SUBMITTED',
  approved_by      UUID,
  approved_at      TIMESTAMP(6),
  rejected_by      UUID,
  rejected_at      TIMESTAMP(6),
  reject_reason    TEXT,
  created_at       TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_attcorr_user FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id) ON DELETE CASCADE,
  CONSTRAINT fk_attcorr_attendance FOREIGN KEY (attendance_id)
    REFERENCES sc_attendance.attendances(id) ON DELETE SET NULL,
  CONSTRAINT fk_attcorr_approved_by FOREIGN KEY (approved_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL,
  CONSTRAINT fk_attcorr_rejected_by FOREIGN KEY (rejected_by)
    REFERENCES sc_user.users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_attcorr_user_date
  ON sc_attendance.attendance_corrections(user_id, correction_date);

CREATE INDEX IF NOT EXISTS idx_attcorr_status_date
  ON sc_attendance.attendance_corrections(status, correction_date);

CREATE INDEX IF NOT EXISTS idx_attcorr_user_status
  ON sc_attendance.attendance_corrections(user_id, status);

CREATE TABLE IF NOT EXISTS sc_attendance.attendance_correction_attachments (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  correction_id  UUID NOT NULL,
  url            TEXT,
  filename       VARCHAR(256),
  created_at     TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_attcorratt_corr FOREIGN KEY (correction_id)
    REFERENCES sc_attendance.attendance_corrections(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_attcorratt_corr
  ON sc_attendance.attendance_correction_attachments(correction_id);

ALTER TABLE sc_attendance.attendances
  ADD COLUMN IF NOT EXISTS correction_request_id UUID,
  ADD COLUMN IF NOT EXISTS is_corrected BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS correction_approved_at TIMESTAMP(6),
  ADD COLUMN IF NOT EXISTS correction_approved_by UUID;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.table_constraints
    WHERE table_schema = 'sc_attendance'
      AND table_name = 'attendances'
      AND constraint_name = 'fk_att_correction_request'
  ) THEN
    ALTER TABLE sc_attendance.attendances
      ADD CONSTRAINT fk_att_correction_request
      FOREIGN KEY (correction_request_id)
      REFERENCES sc_attendance.attendance_corrections(id)
      ON DELETE SET NULL;
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.table_constraints
    WHERE table_schema = 'sc_attendance'
      AND table_name = 'attendances'
      AND constraint_name = 'fk_att_correction_approved_by'
  ) THEN
    ALTER TABLE sc_attendance.attendances
      ADD CONSTRAINT fk_att_correction_approved_by
      FOREIGN KEY (correction_approved_by)
      REFERENCES sc_user.users(id)
      ON DELETE SET NULL;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_att_correction_request
  ON sc_attendance.attendances(correction_request_id);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_trigger tg
    JOIN pg_class c ON c.oid = tg.tgrelid
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE tg.tgname = 'trg_attendance_corrections_updated'
      AND n.nspname = 'sc_attendance'
      AND c.relname = 'attendance_corrections'
  ) THEN
    CREATE TRIGGER trg_attendance_corrections_updated
    BEFORE UPDATE ON sc_attendance.attendance_corrections
    FOR EACH ROW
    EXECUTE FUNCTION sc_attendance.set_updated_at();
  END IF;
END $$;