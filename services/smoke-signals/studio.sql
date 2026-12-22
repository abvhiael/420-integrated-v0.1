-- SS-12 commerce terms are not financial authority. Only 420Pay decides
-- settlement/refund state. Premium bodies are never ordinary publications.
CREATE TABLE IF NOT EXISTS smoke_signals.studio_business(
 subject text PRIMARY KEY REFERENCES smoke_signals.profiles(subject),
 merchant text UNIQUE NOT NULL CHECK(merchant ~ '^0x[0-9a-f]{64}$'),
 label text NOT NULL CHECK(char_length(label) BETWEEN 1 AND 80),
 enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE IF NOT EXISTS smoke_signals.studio_offers(
 id uuid PRIMARY KEY,
 creator text NOT NULL REFERENCES smoke_signals.profiles(subject),
 kind text NOT NULL CHECK(kind IN ('tip','subscription')),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 100),
 price numeric(78,0) NOT NULL CHECK(price>0 AND price<115792089237316195423570985008687907853269984665640564039457584007913129639936),
 days integer NOT NULL CHECK((kind='tip' AND days=0) OR (kind='subscription' AND days=30)),
 enabled boolean NOT NULL DEFAULT true
);
CREATE INDEX IF NOT EXISTS ss_studio_offers_creator ON smoke_signals.studio_offers(creator,id);
CREATE TABLE IF NOT EXISTS smoke_signals.studio_premium(
 id uuid PRIMARY KEY,
 offer_id uuid NOT NULL REFERENCES smoke_signals.studio_offers(id),
 title text NOT NULL CHECK(char_length(title) BETWEEN 1 AND 100),
 body text NOT NULL CHECK(char_length(body) BETWEEN 1 AND 20000),
 enabled boolean NOT NULL DEFAULT true,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TABLE IF NOT EXISTS smoke_signals.studio_orders(
 id text PRIMARY KEY CHECK(id ~ '^0x[0-9a-f]{64}$'),
 offer_id uuid NOT NULL REFERENCES smoke_signals.studio_offers(id),
 buyer text NOT NULL REFERENCES smoke_signals.profiles(subject),
 seller text NOT NULL REFERENCES smoke_signals.profiles(subject),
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
CREATE INDEX IF NOT EXISTS ss_studio_orders_buyer ON smoke_signals.studio_orders(buyer,offer_id,created_at DESC);
CREATE INDEX IF NOT EXISTS ss_studio_orders_seller ON smoke_signals.studio_orders(seller,created_at DESC);
CREATE TABLE IF NOT EXISTS smoke_signals.studio_collaborations(
 id uuid PRIMARY KEY,
 sponsor text NOT NULL REFERENCES smoke_signals.profiles(subject),
 creator text NOT NULL REFERENCES smoke_signals.profiles(subject),
 campaign text NOT NULL CHECK(campaign ~ '^0x[0-9a-f]{64}$'),
 kind text NOT NULL CHECK(kind IN ('creator','sponsored')),
 state text NOT NULL CHECK(state IN ('invited','accepted','declined','withdrawn')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(sponsor,creator,campaign,kind),CHECK(sponsor<>creator)
);
-- Deletion hides premium and commercial offers without deleting immutable
-- order terms needed to reconcile earned payments and authorized refunds.
CREATE OR REPLACE FUNCTION smoke_signals.erase_studio_profile()
RETURNS trigger LANGUAGE plpgsql SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
BEGIN
 IF NEW.status='deleted' AND OLD.status<>'deleted' THEN
 UPDATE smoke_signals.studio_business SET enabled=false,label='Deleted' WHERE subject=NEW.subject;
 UPDATE smoke_signals.studio_offers SET enabled=false,title='Deleted' WHERE creator=NEW.subject;
 UPDATE smoke_signals.studio_premium SET enabled=false,title='Deleted',body='Deleted' WHERE offer_id IN(SELECT id FROM smoke_signals.studio_offers WHERE creator=NEW.subject);
 UPDATE smoke_signals.studio_collaborations SET state='withdrawn' WHERE sponsor=NEW.subject OR creator=NEW.subject;
 END IF; RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS ss_erase_studio_profile ON smoke_signals.profiles;
CREATE TRIGGER ss_erase_studio_profile AFTER UPDATE OF status ON smoke_signals.profiles FOR EACH ROW EXECUTE FUNCTION smoke_signals.erase_studio_profile();
