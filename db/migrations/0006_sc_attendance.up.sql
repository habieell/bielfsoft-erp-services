DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_extension WHERE extname='pgcrypto') THEN
    CREATE EXTENSION pgcrypto;
  END IF;
END $$;

CREATE SCHEMA IF NOT EXISTS sc_attendance;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'punch_status' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.punch_status AS ENUM
      ('ON_TIME','LATE','ABSENT','EARLY_LEAVE','HOLIDAY_WORK','OUT_OF_SCHEDULE');
  ELSE
    IF NOT EXISTS (
      SELECT 1
      FROM pg_enum e
      JOIN pg_type t ON t.oid = e.enumtypid
      JOIN pg_namespace n ON n.oid = t.typnamespace
      WHERE n.nspname = 'sc_attendance'
        AND t.typname = 'punch_status'
        AND e.enumlabel = 'OUT_OF_SCHEDULE'
    ) THEN
      ALTER TYPE sc_attendance.punch_status ADD VALUE 'OUT_OF_SCHEDULE';
    END IF;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'day_tag' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.day_tag AS ENUM
      ('PRESENT','ABSENT','ON_LEAVE','ON_PERMIT','ON_TRIP','SICK','OFFSITE','COMPENSATION');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'request_type' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.request_type AS ENUM
      ('LEAVE','PERMIT','BUSINESS_TRIP');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'approval_level' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.approval_level AS ENUM
      ('OWNER','SUPERVISOR','MANAGER','DIRECTOR','HR','FINANCE');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'approval_status' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.approval_status AS ENUM
      ('PENDING','APPROVE','REJECT');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'penalty_category' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.penalty_category AS ENUM
      ('NONE','LATE','EARLY_LEAVE','ABSENT');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'request_status' AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.request_status AS ENUM
      ('SUBMITTED','IN_REVIEW','APPROVED','REJECTED','CANCELED');
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_attendance.request_types (
  id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  kind                     sc_attendance.request_type NOT NULL,
  code                     VARCHAR(64) NOT NULL UNIQUE,
  name                     VARCHAR(128) NOT NULL,
  max_days                 INT,
  max_minutes              INT,
  default_day_tag          sc_attendance.day_tag,
  default_penalty_category sc_attendance.penalty_category,
  default_penalty_percent  NUMERIC(5,2),
  affects_payroll          BOOLEAN NOT NULL DEFAULT FALSE,
  created_at               TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMP(6) NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sc_attendance.requests (
  id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  kind                     sc_attendance.request_type NOT NULL,
  type_id                  UUID NOT NULL,
  requester_id             UUID NOT NULL,
  pic_user_id              UUID,
  start_date               DATE,
  end_date                 DATE,
  start_time               TIME,
  end_time                 TIME,
  minutes                  INT,
  note                     TEXT,
  status                   sc_attendance.request_status NOT NULL DEFAULT 'SUBMITTED',
  is_canceled              BOOLEAN NOT NULL DEFAULT FALSE,
  cancel_reason            TEXT,
  amended_from_request_id  UUID,
  amend_reason             TEXT,
  created_at               TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_req_type FOREIGN KEY (type_id)
    REFERENCES sc_attendance.request_types(id) ON DELETE RESTRICT,
  CONSTRAINT fk_req_user FOREIGN KEY (requester_id)
    REFERENCES sc_user.users(id) ON DELETE RESTRICT,
  CONSTRAINT fk_req_pic FOREIGN KEY (pic_user_id)
    REFERENCES sc_user.users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_req_kind_status
  ON sc_attendance.requests(kind, status);

CREATE INDEX IF NOT EXISTS idx_req_requester_kind
  ON sc_attendance.requests(requester_id, kind);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.table_constraints
    WHERE table_schema = 'sc_attendance'
      AND table_name = 'requests'
      AND constraint_name = 'fk_req_amended_from'
  ) THEN
    ALTER TABLE sc_attendance.requests
      ADD CONSTRAINT fk_req_amended_from
      FOREIGN KEY (amended_from_request_id)
      REFERENCES sc_attendance.requests(id)
      ON DELETE SET NULL DEFERRABLE INITIALLY DEFERRED;
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_attendance.request_members (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id UUID NOT NULL,
  user_id    UUID NOT NULL,
  role       VARCHAR(16),
  note       TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_reqmem_req  FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_reqmem_user FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id) ON DELETE RESTRICT,
  CONSTRAINT uq_req_member UNIQUE (request_id, user_id)
);

CREATE TABLE IF NOT EXISTS sc_attendance.request_attachments (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id UUID NOT NULL,
  url        TEXT,
  filename   VARCHAR(256),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_reqatt_req FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS sc_attendance.request_approvals (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id     UUID NOT NULL,
  approver_id    UUID NOT NULL,
  approver_level sc_attendance.approval_level NOT NULL,
  status         sc_attendance.approval_status NOT NULL DEFAULT 'PENDING',
  note           TEXT,
  step_order     INT NOT NULL,
  decided_at     TIMESTAMP(6),
  created_at     TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_rapp_req  FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_rapp_user FOREIGN KEY (approver_id)
    REFERENCES sc_user.users(id) ON DELETE RESTRICT,
  CONSTRAINT uq_req_step UNIQUE (request_id, step_order),
  CONSTRAINT uq_req_approver UNIQUE (request_id, approver_id)
);

CREATE INDEX IF NOT EXISTS idx_rapp_approver_status
  ON sc_attendance.request_approvals(approver_id, status, request_id);

CREATE TABLE IF NOT EXISTS sc_attendance.request_status_history (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id  UUID NOT NULL,
  old_status  sc_attendance.request_status,
  new_status  sc_attendance.request_status NOT NULL,
  actor_id    UUID,
  note        TEXT,
  created_at  TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_rhist_req FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_rhist_actor FOREIGN KEY (actor_id)
    REFERENCES sc_user.users(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_rhist_req_created
  ON sc_attendance.request_status_history(request_id, created_at);

CREATE TABLE IF NOT EXISTS sc_attendance.attendances (
  id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id              UUID NOT NULL,
  date                 DATE NOT NULL,
  session_no           SMALLINT NOT NULL DEFAULT 1,
  schedule_day_id      UUID,
  scheduled_start_time TIME,
  scheduled_end_time   TIME,
  max_late_minutes     INT,
  extend_minutes       INT,
  punch_status         sc_attendance.punch_status,
  day_status           sc_attendance.day_tag,
  penalty_category     sc_attendance.penalty_category NOT NULL DEFAULT 'NONE',
  penalty_percent      NUMERIC(5,2) NOT NULL DEFAULT 0.00,
  late_minutes         INT,
  early_leave_minutes  INT,
  overtime_minutes     INT,
  note                TEXT,
  work_minutes         INT,
  request_id           UUID,
  created_at           TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_att_user FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id) ON DELETE CASCADE,
  CONSTRAINT fk_att_sched FOREIGN KEY (schedule_day_id)
    REFERENCES sc_company.work_schedules_days(id) ON DELETE SET NULL,
  CONSTRAINT fk_att_req FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE SET NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_att_user_date_session
  ON sc_attendance.attendances(user_id, date, session_no);

CREATE TABLE IF NOT EXISTS sc_attendance.attendance_checkins (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  attendance_id UUID NOT NULL UNIQUE,
  latitude_in   VARCHAR(64),
  longitude_in  VARCHAR(64),
  photo_in      TEXT,
  taken_at      TIMESTAMP(6) NOT NULL,
  created_at    TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_acin_att FOREIGN KEY (attendance_id)
    REFERENCES sc_attendance.attendances(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS sc_attendance.attendance_checkouts (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  attendance_id UUID NOT NULL UNIQUE,
  latitude_out  VARCHAR(64),
  longitude_out VARCHAR(64),
  photo_out     TEXT,
  taken_at      TIMESTAMP(6) NOT NULL,
  created_at    TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_acout_att FOREIGN KEY (attendance_id)
    REFERENCES sc_attendance.attendances(id) ON DELETE CASCADE
);

CREATE OR REPLACE FUNCTION sc_attendance.sync_date_on_checkin()
RETURNS trigger AS $$
DECLARE
  v_user_id uuid;
  v_sess smallint;
  v_new_date date;
  v_exists int;
BEGIN
  v_new_date := NEW.taken_at::date;

  SELECT user_id, session_no INTO v_user_id, v_sess
  FROM sc_attendance.attendances
  WHERE id = NEW.attendance_id;

  IF v_user_id IS NULL THEN
    RETURN NEW;
  END IF;

  SELECT 1 INTO v_exists
  FROM sc_attendance.attendances
  WHERE user_id = v_user_id
    AND date = v_new_date
    AND session_no = v_sess
    AND id <> NEW.attendance_id
  LIMIT 1;

  IF COALESCE(v_exists, 0) = 1 THEN
    UPDATE sc_attendance.attendances
    SET updated_at = NOW()
    WHERE id = NEW.attendance_id;
    RETURN NEW;
  END IF;

  UPDATE sc_attendance.attendances
  SET date = v_new_date,
      updated_at = NOW()
  WHERE id = NEW.attendance_id;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_trigger tg
    JOIN pg_class c ON c.oid = tg.tgrelid
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE tg.tgname = 'trg_checkin_sync_date'
      AND n.nspname = 'sc_attendance'
      AND c.relname = 'attendance_checkins'
  ) THEN
    CREATE TRIGGER trg_checkin_sync_date
    AFTER INSERT ON sc_attendance.attendance_checkins
    FOR EACH ROW EXECUTE FUNCTION sc_attendance.sync_date_on_checkin();
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
    WHERE n.nspname = 'sc_attendance' AND p.proname = 'ensure_checkout_after_checkin'
  ) THEN
    DROP FUNCTION sc_attendance.ensure_checkout_after_checkin();
  END IF;
END $$;

CREATE OR REPLACE FUNCTION sc_attendance.ensure_checkout_after_checkin()
RETURNS trigger AS $$
DECLARE
  _in TIMESTAMP;
BEGIN
  SELECT taken_at INTO _in
  FROM sc_attendance.attendance_checkins
  WHERE attendance_id = NEW.attendance_id;

  IF _in IS NOT NULL AND NEW.taken_at < _in THEN
    RAISE EXCEPTION 'Checkout (%) earlier than check-in (%)', NEW.taken_at, _in;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM pg_trigger tg
    JOIN pg_class c ON c.oid = tg.tgrelid
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE tg.tgname = 'trg_checkout_after_checkin'
      AND n.nspname = 'sc_attendance'
      AND c.relname = 'attendance_checkouts'
  ) THEN
    DROP TRIGGER trg_checkout_after_checkin ON sc_attendance.attendance_checkouts;
  END IF;

  CREATE TRIGGER trg_checkout_after_checkin
  BEFORE INSERT OR UPDATE ON sc_attendance.attendance_checkouts
  FOR EACH ROW EXECUTE FUNCTION sc_attendance.ensure_checkout_after_checkin();
END $$;

CREATE OR REPLACE FUNCTION sc_attendance.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END; $$ LANGUAGE plpgsql;

DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY[
    'request_types',
    'requests',
    'request_members',
    'request_attachments',
    'request_approvals',
    'request_status_history',
    'attendances',
    'attendance_checkins',
    'attendance_checkouts'
  ])
  LOOP
    IF NOT EXISTS (
      SELECT 1
      FROM pg_trigger tg
      JOIN pg_class c ON c.oid = tg.tgrelid
      JOIN pg_namespace n ON n.oid = c.relnamespace
      WHERE tg.tgname = format('trg_%s_updated', t)
        AND n.nspname = 'sc_attendance'
        AND c.relname = t
    ) THEN
      EXECUTE format(
        'CREATE TRIGGER trg_%s_updated
           BEFORE UPDATE ON sc_attendance.%s
           FOR EACH ROW
           EXECUTE FUNCTION sc_attendance.set_updated_at();',
        t, t
      );
    END IF;
  END LOOP;
END $$;


CREATE TABLE IF NOT EXISTS sc_attendance.request_dates (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id UUID NOT NULL,
  date       DATE NOT NULL,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_reqdates_req FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT uq_reqdates UNIQUE (request_id, date)
);

CREATE INDEX IF NOT EXISTS idx_reqdates_request
  ON sc_attendance.request_dates(request_id);

CREATE INDEX IF NOT EXISTS idx_reqdates_date
  ON sc_attendance.request_dates(date);