DO $$
BEGIN
  BEGIN
    EXECUTE 'ALTER TYPE sc_attendance.day_tag ADD VALUE IF NOT EXISTS ''COMPENSATION''';
  EXCEPTION WHEN undefined_object THEN
    NULL;
  END;

  BEGIN
    EXECUTE 'ALTER TYPE sc_attendance.punch_status ADD VALUE IF NOT EXISTS ''COMPENSATION''';
  EXCEPTION WHEN undefined_object THEN
    NULL;
  END;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'compensation_basis'
      AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.compensation_basis AS ENUM ('DAY','HOUR');
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'compensation_event_status'
      AND n.nspname = 'sc_attendance'
  ) THEN
    CREATE TYPE sc_attendance.compensation_event_status AS ENUM (
      'PENDING_OWNER',
      'OWNER_REJECTED',
      'PENDING_HR',
      'HR_REJECTED',
      'APPROVED',
      'CANCELED'
    );
  END IF;
END $$;

DROP TABLE IF EXISTS sc_attendance.compensation_event_comp_dates CASCADE;
DROP TABLE IF EXISTS sc_attendance.compensation_event_member_dates CASCADE;
DROP TABLE IF EXISTS sc_attendance.compensation_event_members CASCADE;
DROP TABLE IF EXISTS sc_attendance.compensation_event_dates CASCADE;
DROP TABLE IF EXISTS sc_attendance.compensation_events CASCADE;

CREATE TABLE IF NOT EXISTS sc_attendance.compensation_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  office_id UUID NOT NULL,
  submitted_by_id UUID NOT NULL,
  owner_id UUID,
  hr_id UUID,
  name VARCHAR(255) NOT NULL,
  description TEXT,
  status sc_attendance.compensation_event_status NOT NULL DEFAULT 'PENDING_OWNER',
  owner_decided_by UUID,
  owner_decided_at TIMESTAMP(6),
  owner_reject_reason TEXT,
  hr_decided_by UUID,
  hr_decided_at TIMESTAMP(6),
  hr_reject_reason TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_comp_event_office
    FOREIGN KEY (office_id)
    REFERENCES sc_company.offices(id)
    ON DELETE RESTRICT,
  CONSTRAINT fk_comp_event_submitted_by
    FOREIGN KEY (submitted_by_id)
    REFERENCES sc_user.users(id)
    ON DELETE RESTRICT,
  CONSTRAINT fk_comp_event_owner
    FOREIGN KEY (owner_id)
    REFERENCES sc_user.users(id)
    ON DELETE SET NULL,
  CONSTRAINT fk_comp_event_hr
    FOREIGN KEY (hr_id)
    REFERENCES sc_user.users(id)
    ON DELETE SET NULL,
  CONSTRAINT fk_comp_event_owner_decider
    FOREIGN KEY (owner_decided_by)
    REFERENCES sc_user.users(id)
    ON DELETE SET NULL,
  CONSTRAINT fk_comp_event_hr_decider
    FOREIGN KEY (hr_decided_by)
    REFERENCES sc_user.users(id)
    ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_comp_events_office
  ON sc_attendance.compensation_events(office_id);

CREATE INDEX IF NOT EXISTS idx_comp_events_status
  ON sc_attendance.compensation_events(status);

CREATE INDEX IF NOT EXISTS idx_comp_events_submitted_by
  ON sc_attendance.compensation_events(submitted_by_id);

CREATE INDEX IF NOT EXISTS idx_comp_events_owner
  ON sc_attendance.compensation_events(owner_id);

CREATE INDEX IF NOT EXISTS idx_comp_events_hr
  ON sc_attendance.compensation_events(hr_id);

CREATE INDEX IF NOT EXISTS idx_comp_events_name
  ON sc_attendance.compensation_events(name);

CREATE TABLE IF NOT EXISTS sc_attendance.compensation_event_dates (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id UUID NOT NULL,
  event_date DATE NOT NULL,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_comp_ed_event
    FOREIGN KEY (event_id)
    REFERENCES sc_attendance.compensation_events(id)
    ON DELETE CASCADE,
  CONSTRAINT uq_comp_ed UNIQUE (event_id, event_date)
);

CREATE INDEX IF NOT EXISTS idx_comp_ed_event
  ON sc_attendance.compensation_event_dates(event_id);

CREATE INDEX IF NOT EXISTS idx_comp_ed_date
  ON sc_attendance.compensation_event_dates(event_date);

CREATE TABLE IF NOT EXISTS sc_attendance.compensation_event_members (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  event_id UUID NOT NULL,
  user_id UUID NOT NULL,
  job_text TEXT,
  sort_order INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_comp_mem_event
    FOREIGN KEY (event_id)
    REFERENCES sc_attendance.compensation_events(id)
    ON DELETE CASCADE,
  CONSTRAINT fk_comp_mem_user
    FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id)
    ON DELETE CASCADE,
  CONSTRAINT uq_comp_mem_event_user UNIQUE (event_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_comp_mem_event
  ON sc_attendance.compensation_event_members(event_id);

CREATE INDEX IF NOT EXISTS idx_comp_mem_user
  ON sc_attendance.compensation_event_members(user_id);

CREATE INDEX IF NOT EXISTS idx_comp_mem_event_sort
  ON sc_attendance.compensation_event_members(event_id, sort_order);

CREATE TABLE IF NOT EXISTS sc_attendance.compensation_event_member_dates (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  member_id UUID NOT NULL,
  event_date_id UUID NOT NULL,
  event_basis sc_attendance.compensation_basis NOT NULL DEFAULT 'DAY',
  event_start_time TIME,
  event_end_time TIME,
  note TEXT,
  sort_order INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_comp_mdate_member
    FOREIGN KEY (member_id)
    REFERENCES sc_attendance.compensation_event_members(id)
    ON DELETE CASCADE,
  CONSTRAINT fk_comp_mdate_event_date
    FOREIGN KEY (event_date_id)
    REFERENCES sc_attendance.compensation_event_dates(id)
    ON DELETE CASCADE,
  CONSTRAINT uq_comp_mdate UNIQUE (member_id, event_date_id),
  CONSTRAINT chk_comp_event_basis CHECK (
    (event_basis = 'DAY' AND event_start_time IS NULL AND event_end_time IS NULL)
    OR
    (event_basis = 'HOUR' AND event_start_time IS NOT NULL AND event_end_time IS NOT NULL AND event_start_time < event_end_time)
  )
);

CREATE INDEX IF NOT EXISTS idx_comp_mdate_member
  ON sc_attendance.compensation_event_member_dates(member_id);

CREATE INDEX IF NOT EXISTS idx_comp_mdate_event_date
  ON sc_attendance.compensation_event_member_dates(event_date_id);

CREATE INDEX IF NOT EXISTS idx_comp_mdate_member_sort
  ON sc_attendance.compensation_event_member_dates(member_id, sort_order);

CREATE TABLE IF NOT EXISTS sc_attendance.compensation_event_comp_dates (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  member_date_id UUID NOT NULL,
  compensation_date DATE NOT NULL,
  note TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_comp_cd_member_date
    FOREIGN KEY (member_date_id)
    REFERENCES sc_attendance.compensation_event_member_dates(id)
    ON DELETE CASCADE,
  CONSTRAINT uq_comp_cd UNIQUE (member_date_id, compensation_date)
);

CREATE INDEX IF NOT EXISTS idx_comp_cd_member_date
  ON sc_attendance.compensation_event_comp_dates(member_date_id);

CREATE INDEX IF NOT EXISTS idx_comp_cd_date
  ON sc_attendance.compensation_event_comp_dates(compensation_date);

ALTER TABLE sc_attendance.attendances
  DROP CONSTRAINT IF EXISTS fk_att_comp_member;

ALTER TABLE sc_attendance.attendances
  DROP CONSTRAINT IF EXISTS fk_att_comp_member_date;

ALTER TABLE sc_attendance.attendances
  DROP CONSTRAINT IF EXISTS fk_att_comp_comp_date;

ALTER TABLE sc_attendance.attendances
  DROP COLUMN IF EXISTS compensation_member_id;

ALTER TABLE sc_attendance.attendances
  DROP COLUMN IF EXISTS compensation_member_date_id;

ALTER TABLE sc_attendance.attendances
  DROP COLUMN IF EXISTS compensation_basis;

ALTER TABLE sc_attendance.attendances
  DROP COLUMN IF EXISTS compensation_start_time;

ALTER TABLE sc_attendance.attendances
  DROP COLUMN IF EXISTS compensation_end_time;

ALTER TABLE sc_attendance.attendances
  ADD COLUMN IF NOT EXISTS compensation_comp_date_id UUID;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.table_constraints
    WHERE table_schema = 'sc_attendance'
      AND table_name = 'attendances'
      AND constraint_name = 'fk_att_comp_comp_date'
  ) THEN
    ALTER TABLE sc_attendance.attendances
      ADD CONSTRAINT fk_att_comp_comp_date
      FOREIGN KEY (compensation_comp_date_id)
      REFERENCES sc_attendance.compensation_event_comp_dates(id)
      ON DELETE CASCADE;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_att_comp_comp_date
  ON sc_attendance.attendances(compensation_comp_date_id);

CREATE OR REPLACE FUNCTION sc_attendance.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY[
    'compensation_events',
    'compensation_event_dates',
    'compensation_event_members',
    'compensation_event_member_dates',
    'compensation_event_comp_dates'
  ])
  LOOP
    EXECUTE format('DROP TRIGGER IF EXISTS trg_%s_updated ON sc_attendance.%s;', t, t);
    EXECUTE format(
      'CREATE TRIGGER trg_%s_updated
         BEFORE UPDATE ON sc_attendance.%s
         FOR EACH ROW
         EXECUTE FUNCTION sc_attendance.set_updated_at();',
      t, t
    );
  END LOOP;
END $$;