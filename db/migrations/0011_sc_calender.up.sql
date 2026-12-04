CREATE SCHEMA IF NOT EXISTS sc_calendar;

CREATE TABLE sc_calendar.days (
  date                 date         PRIMARY KEY,
  year                 integer      NOT NULL,
  month                integer      NOT NULL,
  day                  integer      NOT NULL,
  day_of_week          smallint     NOT NULL,
  is_weekend           boolean      NOT NULL DEFAULT FALSE,
  is_working_day       boolean      NOT NULL DEFAULT TRUE,
  is_holiday           boolean      NOT NULL DEFAULT FALSE,
  is_national_holiday  boolean      NOT NULL DEFAULT FALSE,
  is_joint_leave       boolean      NOT NULL DEFAULT FALSE,
  description          varchar(255) NOT NULL DEFAULT '',
  source               varchar(20)  NOT NULL DEFAULT 'SYSTEM',
  ref                  varchar(255) NOT NULL DEFAULT '',
  created_at           timestamptz  NOT NULL DEFAULT now(),
  updated_at           timestamptz  NOT NULL DEFAULT now(),
  CONSTRAINT sc_calendar_days_year_check  CHECK (year = EXTRACT(YEAR FROM date)),
  CONSTRAINT sc_calendar_days_month_check CHECK (month = EXTRACT(MONTH FROM date)),
  CONSTRAINT sc_calendar_days_day_check   CHECK (day = EXTRACT(DAY FROM date)),
  CONSTRAINT sc_calendar_days_dow_check   CHECK (day_of_week = EXTRACT(DOW FROM date))
);

CREATE INDEX idx_sc_calendar_days_year                ON sc_calendar.days (year);
CREATE INDEX idx_sc_calendar_days_year_month          ON sc_calendar.days (year, month);
CREATE INDEX idx_sc_calendar_days_date                ON sc_calendar.days (date);
CREATE INDEX idx_sc_calendar_days_is_working_day      ON sc_calendar.days (is_working_day);
CREATE INDEX idx_sc_calendar_days_is_holiday          ON sc_calendar.days (is_holiday);
CREATE INDEX idx_sc_calendar_days_is_national_holiday ON sc_calendar.days (is_national_holiday);
CREATE INDEX idx_sc_calendar_days_is_joint_leave      ON sc_calendar.days (is_joint_leave);

CREATE OR REPLACE FUNCTION sc_calendar.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_trigger
    WHERE tgname = 'trg_calendar_days_updated'
      AND tgrelid = 'sc_calendar.days'::regclass
  ) THEN
    CREATE TRIGGER trg_calendar_days_updated
      BEFORE UPDATE ON sc_calendar.days
      FOR EACH ROW
      EXECUTE FUNCTION sc_calendar.set_updated_at();
  END IF;
END $$;