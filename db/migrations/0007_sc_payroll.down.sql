DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY[
    'payroll_slip_items',
    'payroll_slips',
    'payroll_periods',
    'component_formulas',
    'formulas',
    'daily_deductions',
    'daily_deduction_enrollments',
    'daily_deduction_types',
    'office_payroll_rule_refs',
    'ptkp_rates',
    'payroll_rules'
  ]) LOOP
    EXECUTE format('DROP TABLE IF EXISTS sc_payroll.%I CASCADE;', t);
  END LOOP;
END $$;

DROP FUNCTION IF EXISTS sc_payroll.set_updated_at();