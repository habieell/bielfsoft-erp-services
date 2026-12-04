DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='departments'
      AND constraint_name='fk_dept_supervisor_user'
  ) THEN
    ALTER TABLE sc_company.departments
      DROP CONSTRAINT fk_dept_supervisor_user;
  END IF;

  IF EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='departments'
      AND constraint_name='fk_dept_manager_user'
  ) THEN
    ALTER TABLE sc_company.departments
      DROP CONSTRAINT fk_dept_manager_user;
  END IF;

  IF EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='departments'
      AND constraint_name='fk_dept_director_user'
  ) THEN
    ALTER TABLE sc_company.departments
      DROP CONSTRAINT fk_dept_director_user;
  END IF;
END $$;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='offices'
      AND constraint_name='fk_office_hr_user'
  ) THEN
    ALTER TABLE sc_company.offices
      DROP CONSTRAINT fk_office_hr_user;
  END IF;

  IF EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='offices'
      AND constraint_name='fk_office_finance_user'
  ) THEN
    ALTER TABLE sc_company.offices
      DROP CONSTRAINT fk_office_finance_user;
  END IF;
END $$;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_contract'
      AND table_name='contracts'
      AND constraint_name='fk_ct_user'
  ) THEN
    ALTER TABLE sc_contract.contracts
      DROP CONSTRAINT fk_ct_user;
  END IF;
END $$;

DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY['users','contacts','addresses','educations','documents','statuses','families'])
  LOOP
    IF to_regclass('sc_user.' || t) IS NOT NULL THEN
      IF EXISTS (
        SELECT 1
        FROM pg_trigger tg
        JOIN pg_class c ON c.oid = tg.tgrelid
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE tg.tgname = format('trg_%s_updated', t)
          AND n.nspname = 'sc_user'
          AND c.relname = t
      ) THEN
        EXECUTE format('DROP TRIGGER trg_%s_updated ON sc_user.%s;', t, t);
      END IF;
    END IF;
  END LOOP;
END $$;

DROP FUNCTION IF EXISTS sc_user.set_updated_at();

DROP TABLE IF EXISTS sc_user.families   CASCADE;
DROP TABLE IF EXISTS sc_user.statuses   CASCADE;
DROP TABLE IF EXISTS sc_user.documents  CASCADE;
DROP TABLE IF EXISTS sc_user.educations CASCADE;
DROP TABLE IF EXISTS sc_user.addresses  CASCADE;
DROP TABLE IF EXISTS sc_user.contacts   CASCADE;
DROP TABLE IF EXISTS sc_user.users      CASCADE;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='tax_status' AND n.nspname='sc_user'
  ) THEN
    DROP TYPE sc_user.tax_status;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='family_relation' AND n.nspname='sc_user'
  ) THEN
    DROP TYPE sc_user.family_relation;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='marital_status' AND n.nspname='sc_user'
  ) THEN
    DROP TYPE sc_user.marital_status;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='document_type' AND n.nspname='sc_user'
  ) THEN
    DROP TYPE sc_user.document_type;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='education_level' AND n.nspname='sc_user'
  ) THEN
    DROP TYPE sc_user.education_level;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='address_type' AND n.nspname='sc_user'
  ) THEN
    DROP TYPE sc_user.address_type;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='blood_type' AND n.nspname='sc_user'
  ) THEN
    DROP TYPE sc_user.blood_type;
  END IF;
END $$;