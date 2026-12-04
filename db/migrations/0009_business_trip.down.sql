DROP TABLE IF EXISTS sc_attendance.business_trip_finance_payment_attachments;
DROP TABLE IF EXISTS sc_attendance.business_trip_finance_payments;
DROP TABLE IF EXISTS sc_attendance.business_trip_expense_attachments;
DROP TABLE IF EXISTS sc_attendance.business_trip_expenses;
DROP TABLE IF EXISTS sc_attendance.business_trip_advance_items;
DROP TABLE IF EXISTS sc_attendance.business_trip_advances;
DROP TABLE IF EXISTS sc_attendance.business_trip_costs;
DROP TABLE IF EXISTS sc_attendance.business_trip_details;


DO $$
BEGIN
  PERFORM 1 FROM pg_type t
  JOIN pg_namespace n ON n.oid = t.typnamespace
  WHERE t.typname = 'trip_payment_kind'
    AND n.nspname = 'sc_attendance';
  IF FOUND THEN
    DROP TYPE sc_attendance.trip_payment_kind;
  END IF;

  PERFORM 1 FROM pg_type t
  JOIN pg_namespace n ON n.oid = t.typnamespace
  WHERE t.typname = 'trip_pay_to'
    AND n.nspname = 'sc_attendance';
  IF FOUND THEN
    DROP TYPE sc_attendance.trip_pay_to;
  END IF;

  PERFORM 1 FROM pg_type t
  JOIN pg_namespace n ON n.oid = t.typnamespace
  WHERE t.typname = 'trip_payer_type'
    AND n.nspname = 'sc_attendance';
  IF FOUND THEN
    DROP TYPE sc_attendance.trip_payer_type;
  END IF;

  PERFORM 1 FROM pg_type t
  JOIN pg_namespace n ON n.oid = t.typnamespace
  WHERE t.typname = 'trip_expense_category'
    AND n.nspname = 'sc_attendance';
  IF FOUND THEN
    DROP TYPE sc_attendance.trip_expense_category;
  END IF;

  PERFORM 1 FROM pg_type t
  JOIN pg_namespace n ON n.oid = t.typnamespace
  WHERE t.typname = 'trip_region'
    AND n.nspname = 'sc_attendance';
  IF FOUND THEN
    DROP TYPE sc_attendance.trip_region;
  END IF;
END $$;