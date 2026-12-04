DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY['meeting_rooms','meeting_room_bookings'])
  LOOP
    IF to_regclass('sc_book.' || t) IS NOT NULL THEN
      IF EXISTS (
        SELECT 1
        FROM pg_trigger tg
        JOIN pg_class c ON c.oid = tg.tgrelid
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE tg.tgname = format('trg_%s_updated', t)
          AND n.nspname = 'sc_book'
          AND c.relname = t
      ) THEN
        EXECUTE format('DROP TRIGGER trg_%s_updated ON sc_book.%s;', t, t);
      END IF;
    END IF;
  END LOOP;
END $$;

DROP FUNCTION IF EXISTS sc_book.set_updated_at();

DROP TABLE IF EXISTS sc_book.meeting_room_bookings CASCADE;
DROP TABLE IF EXISTS sc_book.meeting_rooms CASCADE;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'meeting_room_booking_status' AND n.nspname = 'sc_book'
  ) THEN
    DROP TYPE sc_book.meeting_room_booking_status;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE t.typname = 'meeting_room_status' AND n.nspname = 'sc_book'
  ) THEN
    DROP TYPE sc_book.meeting_room_status;
  END IF;
END $$;