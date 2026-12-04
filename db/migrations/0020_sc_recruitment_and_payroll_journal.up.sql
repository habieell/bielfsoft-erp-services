CREATE SCHEMA IF NOT EXISTS sc_recruitment;

CREATE TABLE IF NOT EXISTS sc_recruitment.job_postings (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug            VARCHAR(140) NOT NULL UNIQUE,
  title           VARCHAR(200) NOT NULL,
  department_name VARCHAR(120) NOT NULL DEFAULT '',
  location        VARCHAR(150) NOT NULL DEFAULT '',
  employment_type VARCHAR(40)  NOT NULL DEFAULT 'FULL_TIME',
  work_mode       VARCHAR(40)  NOT NULL DEFAULT 'HYBRID',
  salary_min      BIGINT       NOT NULL DEFAULT 0 CHECK (salary_min >= 0),
  salary_max      BIGINT       NOT NULL DEFAULT 0 CHECK (salary_max >= 0),
  description     TEXT         NOT NULL DEFAULT '',
  requirements    TEXT         NOT NULL DEFAULT '',
  status          VARCHAR(24)  NOT NULL DEFAULT 'DRAFT'
                  CHECK (status IN ('DRAFT', 'PUBLISHED', 'CLOSED')),
  published_at    TIMESTAMPTZ,
  created_by      UUID,
  created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_job_postings_status ON sc_recruitment.job_postings(status, published_at DESC);

CREATE TABLE IF NOT EXISTS sc_recruitment.job_channel_publications (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id          UUID         NOT NULL REFERENCES sc_recruitment.job_postings(id) ON DELETE CASCADE,
  channel         VARCHAR(40)  NOT NULL CHECK (channel IN ('CAREER_PORTAL', 'GLINTS', 'JOBSTREET_SEEK')),
  external_job_id VARCHAR(160),
  status          VARCHAR(24)  NOT NULL DEFAULT 'PENDING'
                  CHECK (status IN ('PENDING', 'PUBLISHED', 'FAILED', 'UNPUBLISHED')),
  last_synced_at  TIMESTAMPTZ,
  last_error      TEXT,
  created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_job_channel UNIQUE (job_id, channel)
);

CREATE TABLE IF NOT EXISTS sc_recruitment.candidates (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email         VARCHAR(255) NOT NULL UNIQUE,
  full_name     VARCHAR(180) NOT NULL,
  phone         VARCHAR(60)  NOT NULL DEFAULT '',
  linkedin_url  TEXT         NOT NULL DEFAULT '',
  portfolio_url TEXT         NOT NULL DEFAULT '',
  created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- UNIQUE(job_id, candidate_id) prevents duplicate applications on re-import/retry,
-- while allowing the same candidate to hold distinct applications across multiple jobs.
CREATE TABLE IF NOT EXISTS sc_recruitment.applications (
  id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  job_id                  UUID         NOT NULL REFERENCES sc_recruitment.job_postings(id) ON DELETE CASCADE,
  candidate_id            UUID         NOT NULL REFERENCES sc_recruitment.candidates(id) ON DELETE CASCADE,
  source_channel          VARCHAR(40)  NOT NULL DEFAULT 'CAREER_PORTAL'
                          CHECK (source_channel IN ('CAREER_PORTAL', 'GLINTS', 'JOBSTREET_SEEK', 'REFERRAL')),
  external_application_id VARCHAR(160),
  stage                   VARCHAR(24)  NOT NULL DEFAULT 'APPLIED'
                          CHECK (stage IN ('APPLIED', 'SCREENING', 'INTERVIEW', 'OFFER', 'HIRED', 'REJECTED')),
  cv_url                  TEXT         NOT NULL DEFAULT '',
  cv_filename             VARCHAR(255) NOT NULL DEFAULT '',
  cover_letter            TEXT         NOT NULL DEFAULT '',
  notes                   TEXT         NOT NULL DEFAULT '',
  hired_user_id           UUID,
  created_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_application_job_candidate UNIQUE (job_id, candidate_id)
);

CREATE INDEX IF NOT EXISTS idx_applications_job_stage ON sc_recruitment.applications(job_id, stage, created_at DESC);

CREATE TABLE IF NOT EXISTS sc_recruitment.application_stage_logs (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  application_id UUID        NOT NULL REFERENCES sc_recruitment.applications(id) ON DELETE CASCADE,
  from_stage     VARCHAR(24) NOT NULL,
  to_stage       VARCHAR(24) NOT NULL,
  actor_id       UUID,
  note           TEXT        NOT NULL DEFAULT '',
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Payroll <-> Finance (Mekari Jurnal) Reconciliation Schema
CREATE SCHEMA IF NOT EXISTS sc_payroll;

CREATE TABLE IF NOT EXISTS sc_payroll.journal_batches (
  id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  period               CHAR(7)      NOT NULL UNIQUE, -- YYYY-MM (idempotent per period)
  idempotency_key      VARCHAR(120) NOT NULL UNIQUE,
  status               VARCHAR(24)  NOT NULL DEFAULT 'APPROVED'
                       CHECK (status IN ('DRAFT', 'APPROVED', 'EXPORTED', 'POSTED')),
  total_debit          BIGINT       NOT NULL DEFAULT 0 CHECK (total_debit >= 0),
  total_credit         BIGINT       NOT NULL DEFAULT 0 CHECK (total_credit >= 0),
  external_system      VARCHAR(40)  NOT NULL DEFAULT 'MEKARI_JURNAL',
  external_journal_ref VARCHAR(120),
  exported_at          TIMESTAMPTZ,
  posted_at            TIMESTAMPTZ,
  created_by           UUID,
  created_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_journal_balanced CHECK (total_debit = total_credit)
);

CREATE TABLE IF NOT EXISTS sc_payroll.journal_lines (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  batch_id     UUID         NOT NULL REFERENCES sc_payroll.journal_batches(id) ON DELETE CASCADE,
  account_code VARCHAR(40)  NOT NULL,
  account_name VARCHAR(150) NOT NULL,
  cost_center  VARCHAR(80)  NOT NULL DEFAULT '',
  debit        BIGINT       NOT NULL DEFAULT 0 CHECK (debit >= 0),
  credit       BIGINT       NOT NULL DEFAULT 0 CHECK (credit >= 0),
  description  TEXT         NOT NULL DEFAULT '',
  created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_journal_line_one_side CHECK ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0))
);

CREATE INDEX IF NOT EXISTS idx_payroll_journal_lines_batch ON sc_payroll.journal_lines(batch_id);
