CREATE SCHEMA IF NOT EXISTS smoke_signals;
CREATE TABLE IF NOT EXISTS smoke_signals.profiles (
 subject text PRIMARY KEY CHECK(subject ~ '^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'),
 handle text UNIQUE NOT NULL CHECK(handle ~ '^[a-z0-9_]{3,30}$'),
 display_name text NOT NULL CHECK(char_length(display_name)<=80),
 bio text NOT NULL DEFAULT '' CHECK(char_length(bio)<=500),
 website text NOT NULL DEFAULT '' CHECK(char_length(website)<=512),
 public boolean NOT NULL DEFAULT false,
 status text NOT NULL DEFAULT 'active' CHECK(status IN ('active','deactivated','suspended','deleted')),
 avatar bytea CHECK(octet_length(avatar)<=2097152),
 banner bytea CHECK(octet_length(banner)<=2097152),
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(status<>'deleted' OR (display_name='' AND bio='' AND website='' AND NOT public AND avatar IS NULL AND banner IS NULL))
);
CREATE INDEX IF NOT EXISTS ss_public_handle ON smoke_signals.profiles(handle) WHERE public AND status='active';
-- Operator owns schema/table. Dedicated runtime role: USAGE on schema,
-- SELECT, INSERT and UPDATE(handle,display_name,bio,website,public,status,avatar,banner,updated_at)
-- on profiles; never DELETE, TRUNCATE, DDL, subject update or central account access.
