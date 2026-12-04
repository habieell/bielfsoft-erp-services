DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY[
    'contracts',
    'contract_component_types',
    'contract_components'
  ])
  LOOP
    IF EXISTS (
      SELECT 1
      FROM pg_trigger tg
      JOIN pg_class c ON c.oid = tg.tgrelid
      JOIN pg_namespace n ON n.oid = c.relnamespace
      WHERE tg.tgname = format('trg_%s_updated', t)
        AND n.nspname = 'sc_contract'
        AND c.relname = t
    ) THEN
      EXECUTE format('DROP TRIGGER %I ON sc_contract.%I;', format('trg_%s_updated', t), t);
    END IF;
  END LOOP;

  IF EXISTS (
    SELECT 1
    FROM pg_proc p
    JOIN pg_namespace n ON n.oid = p.pronamespace
    WHERE n.nspname = 'sc_contract'
      AND p.proname = 'set_updated_at'
  ) THEN
    EXECUTE $sql$DROP FUNCTION sc_contract.set_updated_at()$sql$;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = 'sc_contract'
      AND c.relname = 'contract_components'
  ) THEN
    EXECUTE $sql$DROP TABLE sc_contract.contract_components CASCADE$sql$;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = 'sc_contract'
      AND c.relname = 'contract_component_types'
  ) THEN
    EXECUTE $sql$DROP TABLE sc_contract.contract_component_types CASCADE$sql$;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = 'sc_contract'
      AND c.relname = 'contracts'
  ) THEN
    EXECUTE $sql$DROP TABLE sc_contract.contracts CASCADE$sql$;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE n.nspname = 'sc_contract'
      AND t.typname = 'calc_basis'
  ) THEN
    EXECUTE $sql$DROP TYPE sc_contract.calc_basis$sql$;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM pg_type t
    JOIN pg_namespace n ON n.oid = t.typnamespace
    WHERE n.nspname = 'sc_contract'
      AND t.typname = 'contract_status'
  ) THEN
    EXECUTE $sql$DROP TYPE sc_contract.contract_status$sql$;
  END IF;
END $$;