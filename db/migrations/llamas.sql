CREATE TABLE llamas (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name TEXT NOT NULL,
  date_of_birth TIMESTAMPTZ NOT NULL,
  last_seen_timestamp TIMESTAMPTZ NOT NULL,
  last_seen_lat DOUBLE PRECISION NOT NULL,
  last_seen_lon DOUBLE PRECISION NOT NULL
);