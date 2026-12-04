DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    JOIN pg_enum e ON e.enumtypid = t.oid
    WHERE t.typname = 'request_status'
      AND n.nspname = 'sc_attendance'
      AND e.enumlabel = 'COMPLETED'
  ) THEN
    ALTER TYPE sc_attendance.request_status
      ADD VALUE 'COMPLETED';
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_reports (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id  UUID NOT NULL,
  summary     TEXT NOT NULL,
  detail      TEXT,
  created_by  UUID NOT NULL,
  created_at  TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btreport_req
    FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE,
  CONSTRAINT fk_btreport_created
    FOREIGN KEY (created_by)
    REFERENCES sc_user.users(id) ON DELETE RESTRICT,
  CONSTRAINT uq_btreport_req UNIQUE (request_id)
);

CREATE TABLE IF NOT EXISTS sc_attendance.business_trip_report_evidences (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id UUID NOT NULL,
  visit_date DATE NOT NULL,
  url        TEXT NOT NULL,
  filename   VARCHAR(256),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_btreportevidence_req
    FOREIGN KEY (request_id)
    REFERENCES sc_attendance.requests(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_btreportevidence_req
  ON sc_attendance.business_trip_report_evidences(request_id);

DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY[
    'business_trip_reports',
    'business_trip_report_evidences'
  ])
  LOOP
    IF NOT EXISTS (
      SELECT 1
      FROM pg_trigger
      WHERE tgname = format('trg_%s_updated', t)
        AND tgrelid = format('sc_attendance.%s', t)::regclass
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