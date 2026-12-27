CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL UNIQUE,
  password_hash text,
  google_sub text UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT users_email_lowercase CHECK (email = lower(email)),
  CONSTRAINT users_has_login_method CHECK (
    password_hash IS NOT NULL OR google_sub IS NOT NULL
  )
);

CREATE TABLE bikes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id uuid NOT NULL REFERENCES users (id),
  name text NOT NULL,
  brand text NOT NULL,
  current_miles numeric(10,1) NOT NULL CHECK (current_miles >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX bikes_owner_id_name_idx ON bikes (owner_id, name);

CREATE TABLE recommended_maintenance (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id uuid NOT NULL REFERENCES users (id),
  component text NOT NULL,
  miles_frequency numeric(10,1) NOT NULL CHECK (miles_frequency > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX recommended_maintenance_owner_component_uidx
  ON recommended_maintenance (owner_id, lower(component));

CREATE TABLE maintenance_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  bike_id uuid NOT NULL REFERENCES bikes (id),
  component_id uuid NOT NULL REFERENCES recommended_maintenance (id),
  miles numeric(10,1) NOT NULL CHECK (miles >= 0),
  performed_at date,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX maintenance_events_latest_idx
  ON maintenance_events (bike_id, component_id, miles DESC, performed_at DESC, created_at DESC);
