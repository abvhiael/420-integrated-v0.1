-- SB-07: application journal for canonical private-custody renditions.
-- Operator alone activates the durable gate. A missing runtime adapter must
-- never silently restore local delivery after activation.
CREATE TABLE shutterbud.canonical_media_policy(
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 required boolean NOT NULL DEFAULT false
);
INSERT INTO shutterbud.canonical_media_policy(singleton) VALUES(true);
CREATE TABLE shutterbud.canonical_media(
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 subject text NOT NULL REFERENCES shutterbud.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('post','visual')),
 source_id uuid NOT NULL,
 slot int NOT NULL CHECK(slot BETWEEN 1 AND 10),
 rendition text NOT NULL CHECK(rendition IN ('main','preview','low')),
 parent_id uuid REFERENCES shutterbud.canonical_media(id),
 CHECK((rendition='main')=(parent_id IS NULL)),
 mime text NOT NULL CHECK(mime IN ('image/png','video/webm')),
 sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),
 size_bytes bigint NOT NULL CHECK(size_bytes BETWEEN 1 AND 12582912),
 source_sha256 text NOT NULL CHECK(source_sha256 ~ '^[0-9a-f]{64}$'),
 scanner text NOT NULL CHECK(length(scanner) BETWEEN 1 AND 100),
 staged bytea,
 target_hash text CHECK(target_hash ~ '^[0-9a-f]{64}$'),
 asset jsonb, plan jsonb,
 commitment text UNIQUE,
 stage text NOT NULL DEFAULT 'STAGED' CHECK(stage IN ('STAGED','PREPARED','UPLOADED','READY','DELETED')),
 withdrawn boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(staged IS NULL OR octet_length(staged)=size_bytes),
 CHECK((stage='STAGED' AND asset IS NULL AND plan IS NULL AND target_hash IS NULL AND commitment IS NULL) OR (stage<>'STAGED' AND asset IS NOT NULL AND plan IS NOT NULL AND target_hash IS NOT NULL AND commitment IS NOT NULL)),
 CHECK(stage<>'DELETED' OR withdrawn),
 CHECK((withdrawn OR stage IN ('READY','DELETED'))=(staged IS NULL))
);
CREATE UNIQUE INDEX sb_canonical_active_slot ON shutterbud.canonical_media(kind,source_id,slot,rendition) WHERE NOT withdrawn;
CREATE INDEX sb_canonical_subject ON shutterbud.canonical_media(subject,id);
CREATE FUNCTION shutterbud.withdraw_canonical_frame() RETURNS trigger
 LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
 BEGIN
  IF TG_TABLE_NAME='post_images' THEN
   UPDATE shutterbud.canonical_media SET withdrawn=true,staged=NULL WHERE kind='post' AND source_id=OLD.post_id AND slot=OLD.slot AND NOT withdrawn;
  ELSE
   UPDATE shutterbud.canonical_media SET withdrawn=true,staged=NULL WHERE kind='visual' AND source_id=OLD.visual_id AND slot=OLD.slot AND NOT withdrawn;
  END IF;
  RETURN OLD;
 END
 $$;
CREATE TRIGGER sb_canonical_post_withdraw AFTER DELETE ON shutterbud.post_images FOR EACH ROW EXECUTE FUNCTION shutterbud.withdraw_canonical_frame();
CREATE TRIGGER sb_canonical_visual_withdraw AFTER DELETE ON shutterbud.visual_frames FOR EACH ROW EXECUTE FUNCTION shutterbud.withdraw_canonical_frame();

CREATE FUNCTION shutterbud.canonical_policy_no_downgrade() RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
BEGIN
 IF OLD.required AND NOT NEW.required THEN RAISE EXCEPTION 'canonical mode cannot downgrade to restricted byte delivery'; END IF;
 RETURN NEW;
END
$$;
CREATE TRIGGER sb_canonical_policy_sticky BEFORE UPDATE ON shutterbud.canonical_media_policy FOR EACH ROW EXECUTE FUNCTION shutterbud.canonical_policy_no_downgrade();
