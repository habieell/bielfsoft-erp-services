DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='blood_type' AND n.nspname='sc_user'
  ) THEN
    CREATE TYPE sc_user.blood_type AS ENUM ('A','B','AB','O','UNKNOWN');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='address_type' AND n.nspname='sc_user'
  ) THEN
    CREATE TYPE sc_user.address_type AS ENUM ('PARENT_HOME','OWN_HOME','RENTED','DORM','OTHER');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='education_level' AND n.nspname='sc_user'
  ) THEN
    CREATE TYPE sc_user.education_level AS ENUM ('PRIMARY','LOWER_SECONDARY','UPPER_SECONDARY','VOCATIONAL','DIPLOMA','BACHELOR','MASTER','DOCTORATE','OTHER');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='document_type' AND n.nspname='sc_user'
  ) THEN
    CREATE TYPE sc_user.document_type AS ENUM ('KTP','NPWP','KARTU_KELUARGA','IJAZAH_TERAKHIR','TRANSKRIP_NILAI','BPJS_KESEHATAN','BPJS_KETENAGAKERJAAN','SIM','PASSPORT','OTHER');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='marital_status' AND n.nspname='sc_user'
  ) THEN
    CREATE TYPE sc_user.marital_status AS ENUM ('SINGLE','MARRIED');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='family_relation' AND n.nspname='sc_user'
  ) THEN
    CREATE TYPE sc_user.family_relation AS ENUM ('SPOUSE','CHILD','PARENT','SIBLING','OTHER');
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='tax_status' AND n.nspname='sc_user'
  ) THEN
    CREATE TYPE sc_user.tax_status AS ENUM ('TK/0','TK/1','TK/2','TK/3','K/0','K/1','K/2','K/3');
  END IF;
END $$;

DO $$ BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_type t
    JOIN pg_namespace n ON n.oid=t.typnamespace
    WHERE t.typname='document_type' AND n.nspname='sc_user'
  ) THEN
    IF NOT EXISTS (
      SELECT 1
      FROM pg_enum e
      JOIN pg_type t ON t.oid = e.enumtypid
      JOIN pg_namespace n ON n.oid = t.typnamespace
      WHERE t.typname='document_type'
        AND n.nspname='sc_user'
        AND e.enumlabel='KARTU_KELUARGA'
    ) THEN
      ALTER TYPE sc_user.document_type ADD VALUE 'KARTU_KELUARGA';
    END IF;

    IF NOT EXISTS (
      SELECT 1
      FROM pg_enum e
      JOIN pg_type t ON t.oid = e.enumtypid
      JOIN pg_namespace n ON n.oid = t.typnamespace
      WHERE t.typname='document_type'
        AND n.nspname='sc_user'
        AND e.enumlabel='IJAZAH_TERAKHIR'
    ) THEN
      ALTER TYPE sc_user.document_type ADD VALUE 'IJAZAH_TERAKHIR';
    END IF;

    IF NOT EXISTS (
      SELECT 1
      FROM pg_enum e
      JOIN pg_type t ON t.oid = e.enumtypid
      JOIN pg_namespace n ON n.oid = t.typnamespace
      WHERE t.typname='document_type'
        AND n.nspname='sc_user'
        AND e.enumlabel='TRANSKRIP_NILAI'
    ) THEN
      ALTER TYPE sc_user.document_type ADD VALUE 'TRANSKRIP_NILAI';
    END IF;
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS sc_user.users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  auth_id UUID NOT NULL,
  nip VARCHAR(100) NOT NULL,
  first_name VARCHAR(100) NOT NULL,
  last_name VARCHAR(100),
  nickname VARCHAR(100),
  gender CHAR(1),
  birth_place VARCHAR(100),
  birth_date DATE,
  blood_type sc_user.blood_type,
  height INT,
  weight INT,
  photo_url TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT users_auth_unique UNIQUE (auth_id),
  CONSTRAINT users_nip_unique UNIQUE (nip),
  CONSTRAINT fk_users_auth FOREIGN KEY (auth_id) REFERENCES sc_auth.auth(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_users_auth_id ON sc_user.users(auth_id);
CREATE INDEX IF NOT EXISTS idx_users_created_id ON sc_user.users(created_at, id);

CREATE TABLE IF NOT EXISTS sc_user.contacts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL UNIQUE,
  primary_mail VARCHAR(255),
  secondary_mail VARCHAR(255),
  primary_phone VARCHAR(20),
  secondary_phone VARCHAR(20),
  home_phone VARCHAR(20),
  emergency_contact_1 VARCHAR(20),
  emergency_contact_2 VARCHAR(20),
  emergency_contact_3 VARCHAR(20),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_contacts_user FOREIGN KEY (user_id) REFERENCES sc_user.users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_contacts_user ON sc_user.contacts(user_id);

CREATE TABLE IF NOT EXISTS sc_user.addresses (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  address_type sc_user.address_type NOT NULL,
  street VARCHAR(255),
  rt VARCHAR(10),
  rw VARCHAR(10),
  village VARCHAR(100),
  sub_district VARCHAR(100),
  city VARCHAR(100),
  province VARCHAR(100),
  country VARCHAR(100),
  postal_code VARCHAR(20),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_addr_user FOREIGN KEY (user_id) REFERENCES sc_user.users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_addr_user ON sc_user.addresses(user_id);
CREATE INDEX IF NOT EXISTS idx_addr_city_province ON sc_user.addresses(city, province);
CREATE INDEX IF NOT EXISTS idx_addr_postal ON sc_user.addresses(postal_code);

CREATE TABLE IF NOT EXISTS sc_user.educations (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  level sc_user.education_level NOT NULL,
  institution_name VARCHAR(255) NOT NULL,
  major VARCHAR(255),
  location VARCHAR(255),
  entry_year DATE,
  graduation_year DATE,
  grade VARCHAR(20),
  title VARCHAR(20),
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_edu_user FOREIGN KEY (user_id) REFERENCES sc_user.users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_edu_user ON sc_user.educations(user_id);
CREATE INDEX IF NOT EXISTS idx_edu_level ON sc_user.educations(level, user_id);

CREATE TABLE IF NOT EXISTS sc_user.documents (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  document_type sc_user.document_type NOT NULL,
  document_number VARCHAR(100) NOT NULL,
  file_url TEXT,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT documents_type_number_unique UNIQUE (document_type, document_number),
  CONSTRAINT fk_docs_user FOREIGN KEY (user_id) REFERENCES sc_user.users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_docs_user ON sc_user.documents(user_id);

CREATE TABLE IF NOT EXISTS sc_user.statuses (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL UNIQUE,
  marital_status sc_user.marital_status NOT NULL,
  tax_status sc_user.tax_status NOT NULL,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_status_user FOREIGN KEY (user_id) REFERENCES sc_user.users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_status_user ON sc_user.statuses(user_id);
CREATE INDEX IF NOT EXISTS idx_status_marital ON sc_user.statuses(marital_status, user_id);
CREATE INDEX IF NOT EXISTS idx_status_tax ON sc_user.statuses(tax_status, user_id);

CREATE TABLE IF NOT EXISTS sc_user.families (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  relation sc_user.family_relation NOT NULL,
  name VARCHAR(100) NOT NULL,
  birth_date DATE,
  marital_date DATE,
  gender CHAR(1),
  phone VARCHAR(20),
  last_education_level sc_user.education_level,
  last_education_major VARCHAR(255),
  occupation VARCHAR(100),
  position VARCHAR(100),
  is_dependent BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_family_user FOREIGN KEY (user_id) REFERENCES sc_user.users(id) ON DELETE CASCADE
);

ALTER TABLE sc_user.families
  ADD COLUMN IF NOT EXISTS marital_date DATE;

ALTER TABLE sc_user.families
  ADD COLUMN IF NOT EXISTS gender CHAR(1);

ALTER TABLE sc_user.families
  ADD COLUMN IF NOT EXISTS phone VARCHAR(20);

ALTER TABLE sc_user.families
  ADD COLUMN IF NOT EXISTS last_education_level sc_user.education_level;

ALTER TABLE sc_user.families
  ADD COLUMN IF NOT EXISTS last_education_major VARCHAR(255);

ALTER TABLE sc_user.families
  ADD COLUMN IF NOT EXISTS occupation VARCHAR(100);

ALTER TABLE sc_user.families
  ADD COLUMN IF NOT EXISTS position VARCHAR(100);

CREATE INDEX IF NOT EXISTS idx_family_user ON sc_user.families(user_id);
CREATE INDEX IF NOT EXISTS idx_family_relation ON sc_user.families(relation, user_id);
CREATE INDEX IF NOT EXISTS idx_family_phone ON sc_user.families(phone, user_id);
CREATE INDEX IF NOT EXISTS idx_family_ordering ON sc_user.families(user_id, relation, marital_date, birth_date, id);
CREATE INDEX IF NOT EXISTS idx_family_last_education_major
  ON sc_user.families(last_education_major, user_id);

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_contract'
      AND table_name='contracts'
      AND constraint_name='fk_ct_user'
  ) THEN
    ALTER TABLE sc_contract.contracts
      ADD CONSTRAINT fk_ct_user
      FOREIGN KEY (user_id) REFERENCES sc_user.users(id)
      ON DELETE CASCADE;
  END IF;
END $$;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company'
      AND table_name='companies'
      AND constraint_name='fk_company_owner_user'
  ) THEN
    ALTER TABLE sc_company.companies
      ADD CONSTRAINT fk_company_owner_user
      FOREIGN KEY (owner_id)
      REFERENCES sc_user.users(id)
      ON DELETE SET NULL DEFERRABLE INITIALLY DEFERRED;
  END IF;
END $$;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='offices'
      AND constraint_name='fk_office_hr_user'
  ) THEN
    ALTER TABLE sc_company.offices
      ADD CONSTRAINT fk_office_hr_user
      FOREIGN KEY (hr_id) REFERENCES sc_user.users(id)
      ON DELETE SET NULL DEFERRABLE INITIALLY DEFERRED;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='offices'
      AND constraint_name='fk_office_finance_user'
  ) THEN
    ALTER TABLE sc_company.offices
      ADD CONSTRAINT fk_office_finance_user
      FOREIGN KEY (finance_id) REFERENCES sc_user.users(id)
      ON DELETE SET NULL DEFERRABLE INITIALLY DEFERRED;
  END IF;
END $$;

DO $$ BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='departments'
      AND constraint_name='fk_dept_supervisor_user'
  ) THEN
    ALTER TABLE sc_company.departments
      ADD CONSTRAINT fk_dept_supervisor_user
      FOREIGN KEY (supervisor_id) REFERENCES sc_user.users(id)
      ON DELETE SET NULL DEFERRABLE INITIALLY DEFERRED;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='departments'
      AND constraint_name='fk_dept_manager_user'
  ) THEN
    ALTER TABLE sc_company.departments
      ADD CONSTRAINT fk_dept_manager_user
      FOREIGN KEY (manager_id) REFERENCES sc_user.users(id)
      ON DELETE SET NULL DEFERRABLE INITIALLY DEFERRED;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM information_schema.table_constraints
    WHERE table_schema='sc_company' AND table_name='departments'
      AND constraint_name='fk_dept_director_user'
  ) THEN
    ALTER TABLE sc_company.departments
      ADD CONSTRAINT fk_dept_director_user
      FOREIGN KEY (director_id) REFERENCES sc_user.users(id)
      ON DELETE SET NULL DEFERRABLE INITIALLY DEFERRED;
  END IF;
END $$;

CREATE OR REPLACE FUNCTION sc_user.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END; $$ LANGUAGE plpgsql;

DO $$
DECLARE t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY['users','contacts','addresses','educations','documents','statuses','families'])
  LOOP
    EXECUTE format('DROP TRIGGER IF EXISTS trg_%s_updated ON sc_user.%s;', t, t);
    EXECUTE format(
      'CREATE TRIGGER trg_%s_updated
         BEFORE UPDATE ON sc_user.%s
         FOR EACH ROW
         EXECUTE FUNCTION sc_user.set_updated_at();',
      t, t
    );
  END LOOP;
END $$;