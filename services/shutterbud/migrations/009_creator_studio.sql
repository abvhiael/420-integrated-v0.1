-- SB-12 commerce terms are not financial authority. Only 420Pay decides
-- settlement/refund state. Premium bodies are never ordinary publications.
CREATE TABLE IF NOT EXISTS shutterbud.studio_business(
 subject text PRIMARY KEY REFERENCES shutterbud.profiles(subject),
 merchant text UNIQUE NOT NULL CHECK(merchant ~ '^0x[0-9a-f]{64}$'),
 label text NOT NULL CHECK(char_length(label) BETWEEN 1 AND 80),
 enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE IF NOT EXISTS shutterbud.studio_offers(
 id uuid PRIMARY KEY,
 creator text NOT NULL REFERENCES shutterbud.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('tip','subscription')),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 100),
 price numeric(78,0) NOT NULL CHECK(price>0 AND price<115792089237316195423570985008687907853269984665640564039457584007913129639936),
 days integer NOT NULL CHECK((kind='tip' AND days=0) OR (kind='subscription' AND days=30)),
 enabled boolean NOT NULL DEFAULT true
);
CREATE INDEX IF NOT EXISTS sb_studio_offers_creator ON shutterbud.studio_offers(creator,id);
CREATE TABLE IF NOT EXISTS shutterbud.studio_premium(
 id uuid PRIMARY KEY,
 offer_id uuid NOT NULL REFERENCES shutterbud.studio_offers(id),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 100),
 body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 5000),
 enabled boolean NOT NULL DEFAULT true,
 image bytea CHECK(octet_length(image) BETWEEN 1 AND 2097152),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE IF NOT EXISTS shutterbud.studio_orders(
 id text PRIMARY KEY CHECK(id ~ '^0x[0-9a-f]{64}$'),
 offer_id uuid NOT NULL REFERENCES shutterbud.studio_offers(id),
 buyer text NOT NULL REFERENCES shutterbud.profiles(subject),
 seller text NOT NULL REFERENCES shutterbud.profiles(subject),
 payer text NOT NULL CHECK(payer ~ '^0x[0-9a-f]{40}$'),
 payee text NOT NULL CHECK(payee ~ '^0x[0-9a-f]{40}$'),
 merchant text NOT NULL CHECK(merchant ~ '^0x[0-9a-f]{64}$'),
 amount numeric(78,0) NOT NULL CHECK(amount>0 AND amount<115792089237316195423570985008687907853269984665640564039457584007913129639936),
 term_days integer NOT NULL CHECK(term_days IN (0,30)),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at bigint NOT NULL,
 refund_until bigint NOT NULL CHECK(refund_until>=expires_at),
 cancelled boolean NOT NULL DEFAULT false,
 CHECK(buyer<>seller AND payer<>payee)
);
CREATE INDEX IF NOT EXISTS sb_studio_orders_buyer ON shutterbud.studio_orders(buyer,offer_id,created_at DESC);
CREATE INDEX IF NOT EXISTS sb_studio_orders_seller ON shutterbud.studio_orders(seller,created_at DESC);
CREATE TABLE IF NOT EXISTS shutterbud.studio_collaborations(
 id uuid PRIMARY KEY,
 sponsor text NOT NULL REFERENCES shutterbud.profiles(subject),
 creator text NOT NULL REFERENCES shutterbud.profiles(subject),
 campaign text NOT NULL CHECK(campaign ~ '^0x[0-9a-f]{64}$'),
 kind text NOT NULL CHECK(kind IN ('creator','sponsored')),
 state text NOT NULL CHECK(state IN ('invited','accepted','declined','withdrawn')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(sponsor,creator,campaign,kind),CHECK(sponsor<>creator)
);
-- Deletion hides premium and commercial offers without deleting immutable
-- order terms needed to reconcile earned payments and authorized refunds.
CREATE OR REPLACE FUNCTION shutterbud.erase_studio_profile()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$
BEGIN
 IF NEW.status='deleted' AND OLD.status<>'deleted' THEN
 UPDATE shutterbud.studio_business SET enabled=false,label='Deleted' WHERE subject=NEW.subject;
 UPDATE shutterbud.studio_offers SET enabled=false,title='Deleted' WHERE creator=NEW.subject;
 UPDATE shutterbud.studio_premium SET enabled=false,title='Deleted',body='Deleted',image=NULL WHERE offer_id IN(SELECT id FROM shutterbud.studio_offers WHERE creator=NEW.subject);
 UPDATE shutterbud.studio_collaborations SET state='withdrawn' WHERE sponsor=NEW.subject OR creator=NEW.subject;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS sb_erase_studio_profile ON shutterbud.profiles;
CREATE TRIGGER sb_erase_studio_profile AFTER UPDATE OF status ON shutterbud.profiles FOR EACH ROW EXECUTE FUNCTION shutterbud.erase_studio_profile();

ALTER TABLE shutterbud.posts ADD COLUMN sponsorship text NOT NULL DEFAULT '' CHECK(char_length(sponsorship)<=100);
ALTER TABLE shutterbud.visuals ADD COLUMN sponsorship text NOT NULL DEFAULT '' CHECK(char_length(sponsorship)<=100);
-- Prevent alteration or removal after disclosure is first attached.
CREATE FUNCTION shutterbud.freeze_sponsorship() RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,shutterbud AS $$ BEGIN IF NEW.sponsorship<>OLD.sponsorship AND (OLD.sponsorship<>'' OR OLD.state<>'draft' OR NEW.state<>'draft') THEN RAISE EXCEPTION 'sponsorship disclosure immutable'; END IF; RETURN NEW; END $$;
CREATE TRIGGER sb_post_sponsor BEFORE UPDATE OF sponsorship ON shutterbud.posts FOR EACH ROW EXECUTE FUNCTION shutterbud.freeze_sponsorship();
CREATE TRIGGER sb_visual_sponsor BEFORE UPDATE OF sponsorship ON shutterbud.visuals FOR EACH ROW EXECUTE FUNCTION shutterbud.freeze_sponsorship();
