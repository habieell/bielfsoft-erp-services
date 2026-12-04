DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.schemata WHERE schema_name = 'sc_book'
  ) THEN
    EXECUTE 'CREATE SCHEMA sc_book';
  END IF;
END $$;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'meeting_room_status' AND n.nspname = 'sc_book'
  ) THEN
    CREATE TYPE sc_book.meeting_room_status AS ENUM ('ACTIVE', 'INACTIVE');
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'meeting_room_booking_status' AND n.nspname = 'sc_book'
  ) THEN
    CREATE TYPE sc_book.meeting_room_booking_status AS ENUM ('BOOKED', 'CANCEL');
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_book.meeting_rooms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  office_id UUID,
  code VARCHAR(50) NOT NULL,
  name VARCHAR(150) NOT NULL,
  description TEXT,
  capacity INT,
  floor VARCHAR(50),
  status sc_book.meeting_room_status NOT NULL DEFAULT 'ACTIVE',
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT meeting_rooms_code_unique UNIQUE (code),
  CONSTRAINT fk_meeting_rooms_office FOREIGN KEY (office_id)
    REFERENCES sc_company.offices(id)
    ON DELETE SET NULL,
  CONSTRAINT meeting_rooms_capacity_non_negative CHECK (capacity IS NULL OR capacity >= 0)
);

CREATE INDEX IF NOT EXISTS idx_meeting_rooms_office_id
  ON sc_book.meeting_rooms(office_id);
CREATE INDEX IF NOT EXISTS idx_meeting_rooms_status
  ON sc_book.meeting_rooms(status);
CREATE INDEX IF NOT EXISTS idx_meeting_rooms_created_id
  ON sc_book.meeting_rooms(created_at, id);

CREATE TABLE IF NOT EXISTS sc_book.meeting_room_bookings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  meeting_room_id UUID NOT NULL,
  user_id UUID NOT NULL,
  title VARCHAR(200) NOT NULL,
  agenda TEXT,
  booking_date DATE NOT NULL,
  start_at TIMESTAMP(6) NOT NULL,
  end_at TIMESTAMP(6) NOT NULL,
  status sc_book.meeting_room_booking_status NOT NULL DEFAULT 'BOOKED',
  cancel_reason TEXT,
  canceled_at TIMESTAMP(6),
  canceled_by UUID,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_meeting_room_bookings_meeting_room FOREIGN KEY (meeting_room_id)
    REFERENCES sc_book.meeting_rooms(id)
    ON DELETE CASCADE,
  CONSTRAINT fk_meeting_room_bookings_user FOREIGN KEY (user_id)
    REFERENCES sc_user.users(id)
    ON DELETE CASCADE,
  CONSTRAINT fk_meeting_room_bookings_canceled_by FOREIGN KEY (canceled_by)
    REFERENCES sc_user.users(id)
    ON DELETE SET NULL,
  CONSTRAINT meeting_room_bookings_time_check CHECK (end_at > start_at),
  CONSTRAINT meeting_room_bookings_cancel_reason_check CHECK (
    status <> 'CANCEL' OR cancel_reason IS NOT NULL
  ),
  CONSTRAINT meeting_room_bookings_cancel_fields_check CHECK (
    status <> 'CANCEL' OR canceled_at IS NOT NULL
  )
);

CREATE INDEX IF NOT EXISTS idx_meeting_room_bookings_room_date
  ON sc_book.meeting_room_bookings(meeting_room_id, booking_date);
CREATE INDEX IF NOT EXISTS idx_meeting_room_bookings_user_id
  ON sc_book.meeting_room_bookings(user_id);
CREATE INDEX IF NOT EXISTS idx_meeting_room_bookings_status
  ON sc_book.meeting_room_bookings(status);
CREATE INDEX IF NOT EXISTS idx_meeting_room_bookings_start_end
  ON sc_book.meeting_room_bookings(meeting_room_id, start_at, end_at);
CREATE INDEX IF NOT EXISTS idx_meeting_room_bookings_month
  ON sc_book.meeting_room_bookings(booking_date, meeting_room_id, status);

CREATE OR REPLACE FUNCTION sc_book.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY['meeting_rooms','meeting_room_bookings'])
  LOOP
    EXECUTE format('DROP TRIGGER IF EXISTS trg_%s_updated ON sc_book.%s;', t, t);
    EXECUTE format(
      'CREATE TRIGGER trg_%s_updated
         BEFORE UPDATE ON sc_book.%s
         FOR EACH ROW
         EXECUTE FUNCTION sc_book.set_updated_at();',
      t, t
    );
  END LOOP;
END $$;