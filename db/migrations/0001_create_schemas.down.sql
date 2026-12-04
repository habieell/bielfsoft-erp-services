
DO $$
DECLARE s text;
BEGIN
  FOREACH s IN ARRAY ARRAY[
    'sc_assets',
    'sc_payroll',
    'sc_attendance',
    'sc_contract',
    'sc_user',
    'sc_company',
    'sc_auth'
  ]
  LOOP
    EXECUTE format('DROP SCHEMA IF EXISTS %I CASCADE', s);
  END LOOP;
END $$;
