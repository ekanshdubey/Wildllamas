CREATE TABLE llamas (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name TEXT NOT NULL,
  date_of_birth TIMESTAMPTZ NOT NULL,
  last_seen_timestamp TIMESTAMPTZ NOT NULL,
  last_seen_lat DOUBLE PRECISION NOT NULL,
  last_seen_lon DOUBLE PRECISION NOT NULL
);

-- Adding an entry to test later
INSERT INTO llamas (name, date_of_birth, last_seen_timestamp, last_seen_lat, last_seen_lon)
VALUES ('sasha', '2025-05-09', NOW(), 35.0512, -116.2637);