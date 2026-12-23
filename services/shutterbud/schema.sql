CREATE SCHEMA IF NOT EXISTS shutterbud;
CREATE TABLE IF NOT EXISTS shutterbud.profiles (
 subject text PRIMARY KEY CHECK(subject ~ '^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'),
 handle text UNIQUE NOT NULL CHECK(handle ~ '^[a-z0-9_]{3,30}$'),
 display_name text NOT NULL CHECK(char_length(display_name)<=80),
 bio text NOT NULL DEFAULT '' CHECK(char_length(bio)<=500),
 classification text NOT NULL DEFAULT 'personal' CHECK(classification IN ('personal','creator','business')),
 public boolean NOT NULL DEFAULT false,
 discoverable boolean NOT NULL DEFAULT false,
 status text NOT NULL DEFAULT 'active' CHECK(status IN ('active','deactivated','deleted')),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(NOT discoverable OR public),
 CHECK(status='active' OR (NOT public AND NOT discoverable)),
 CHECK(status<>'deleted' OR (display_name='' AND bio='' AND classification='personal'))
);
CREATE INDEX IF NOT EXISTS shutterbud_public_handle ON shutterbud.profiles(handle) WHERE public AND status='active';
