-- SS-14: local safety authority, no financial or identity grants.
CREATE TABLE IF NOT EXISTS smoke_signals.safety_staff(
 subject text PRIMARY KEY REFERENCES smoke_signals.profiles(subject),
 role text NOT NULL CHECK(role IN ('moderator','appeal','emergency')),
 expires_at timestamptz NOT NULL
);
CREATE TABLE IF NOT EXISTS smoke_signals.safety_adults(
 subject text PRIMARY KEY REFERENCES smoke_signals.profiles(subject),
 expires_at timestamptz NOT NULL, assertion_digest text NOT NULL CHECK(assertion_digest ~ '^[0-9a-f]{64}$')
);
CREATE TABLE IF NOT EXISTS smoke_signals.safety_cases(
 id uuid PRIMARY KEY, reporter text NOT NULL REFERENCES smoke_signals.profiles(subject),
 target_kind text NOT NULL CHECK(target_kind IN ('publication','account','community','entry')),
 target_id text NOT NULL, target_subject text NOT NULL REFERENCES smoke_signals.profiles(subject),
 reason text NOT NULL CHECK(reason IN ('spam','harassment','impersonation','engagement-abuse','copyright','unlawful','age','advertising','other')),
 state text NOT NULL DEFAULT 'open' CHECK(state IN ('open','review','decided','appealed','resolved')),
 assigned text REFERENCES smoke_signals.profiles(subject), decision_by text REFERENCES smoke_signals.profiles(subject),
 decision text NOT NULL DEFAULT '' CHECK(decision IN ('','dismiss','hide','restrict','suspend','warn','adult')),
 appeal_by text REFERENCES smoke_signals.profiles(subject),
 appeal_result text NOT NULL DEFAULT '' CHECK(appeal_result IN ('','uphold','reverse')),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(), changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 UNIQUE(reporter,target_kind,target_id,reason)
);
CREATE INDEX IF NOT EXISTS ss_safety_case_queue ON smoke_signals.safety_cases(state,created_at);
CREATE TABLE IF NOT EXISTS smoke_signals.safety_evidence(
 case_id uuid NOT NULL REFERENCES smoke_signals.safety_cases(id),
 kind text NOT NULL CHECK(kind IN ('report','appeal','decision','resolution')),
 digest text NOT NULL CHECK(digest ~ '^[0-9a-f]{64}$'),
 body text NOT NULL CHECK(octet_length(body)<=32768),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(case_id,kind)
);
CREATE TABLE IF NOT EXISTS smoke_signals.safety_actions(
 case_id uuid NOT NULL REFERENCES smoke_signals.safety_cases(id),
 kind text NOT NULL CHECK(kind IN ('hide','restrict','suspend','warn','adult')),
 target_kind text NOT NULL, target_id text NOT NULL,
 expires_at timestamptz, lifted boolean NOT NULL DEFAULT false,
 PRIMARY KEY(case_id,kind)
);
CREATE INDEX IF NOT EXISTS ss_safety_action_target ON smoke_signals.safety_actions(target_kind,target_id) WHERE NOT lifted;
CREATE TABLE IF NOT EXISTS smoke_signals.safety_audit(
 id uuid PRIMARY KEY, case_id uuid NOT NULL REFERENCES smoke_signals.safety_cases(id),
 actor text NOT NULL REFERENCES smoke_signals.profiles(subject),
 action text NOT NULL CHECK(action IN ('report','assign','decide','emergency','appeal','resolve','evidence-read','context-read')),
 occurred_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE OR REPLACE FUNCTION smoke_signals.safety_visible(k text,t text,v text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT NOT EXISTS(SELECT 1 FROM smoke_signals.safety_actions a WHERE a.target_kind=k AND a.target_id=t AND NOT a.lifted AND (a.expires_at IS NULL OR a.expires_at>statement_timestamp())
 AND (a.kind IN ('hide','suspend') OR (a.kind='adult' AND NOT EXISTS(SELECT 1 FROM smoke_signals.safety_adults x WHERE x.subject=v AND x.expires_at>statement_timestamp()))))
$$;
CREATE OR REPLACE FUNCTION smoke_signals.safety_restricted(s text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT EXISTS(SELECT 1 FROM smoke_signals.safety_actions a WHERE a.target_kind='account' AND a.target_id=s AND NOT a.lifted AND a.kind IN ('restrict','suspend') AND (a.expires_at IS NULL OR a.expires_at>statement_timestamp()))
$$;
CREATE OR REPLACE FUNCTION smoke_signals.can_view_published(target uuid,viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT COALESCE(bool_or(l.edge IS NULL) AND bool_and(p.state='published' AND a.status='active' AND smoke_signals.safety_visible('account',p.author,viewer)
 AND NOT smoke_signals.is_blocked(p.author,viewer)
 AND smoke_signals.safety_visible('publication',p.id::text,viewer)
 AND (p.author=viewer OR (p.audience='public' AND smoke_signals.can_view_profile(p.author,viewer))
 OR (p.audience='followers' AND EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles v ON v.subject=f.follower AND v.status='active' WHERE f.author=p.author AND f.follower=viewer)))
 AND NOT EXISTS(SELECT 1 FROM smoke_signals.signal_lineage(target) d WHERE d.level<l.level AND smoke_signals.is_blocked(d.author,l.author))
 ),false)
 FROM smoke_signals.signal_lineage(target) l JOIN smoke_signals.publications p ON p.id=l.id JOIN smoke_signals.profiles a ON a.subject=p.author
$$;
CREATE OR REPLACE FUNCTION smoke_signals.can_read_signal(target uuid,viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT COALESCE((SELECT a.status='active' AND smoke_signals.safety_visible('account',p.author,viewer) AND p.state<>'deleted' AND smoke_signals.safety_visible('publication',p.id::text,viewer) AND
 (p.author=viewer OR smoke_signals.can_view_published(p.id,viewer))
 FROM smoke_signals.publications p JOIN smoke_signals.profiles a ON a.subject=p.author WHERE p.id=target),false)
$$;
CREATE OR REPLACE FUNCTION smoke_signals.can_view_profile(target text,viewer text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT COALESCE((SELECT p.status='active' AND smoke_signals.safety_visible('account',p.subject,viewer) AND NOT smoke_signals.is_blocked(p.subject,viewer)
 AND (p.subject=viewer OR p.public OR EXISTS(SELECT 1 FROM smoke_signals.accepted_followers f JOIN smoke_signals.profiles v ON v.subject=f.follower AND v.status='active' WHERE f.author=p.subject AND f.follower=viewer))
 FROM smoke_signals.profiles p WHERE p.subject=target),false)
$$;
-- Operator retains staff/adult authority; runtime must never INSERT/UPDATE/DELETE those tables.
-- Case/evidence/audit records are separate from rewards, payments and identity.

CREATE TABLE IF NOT EXISTS smoke_signals.safety_ad_policy(
 campaign text PRIMARY KEY CHECK(campaign ~ '^0x[0-9a-f]{64}$'),
 approval_digest text NOT NULL CHECK(approval_digest ~ '^[0-9a-f]{64}$'),
 expires_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS ss_safety_engagement_window ON smoke_signals.engagement(created_at,publication_id);
CREATE OR REPLACE FUNCTION smoke_signals.safety_ad_allowed(s text,c text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT NOT smoke_signals.safety_restricted(s) AND EXISTS(SELECT 1 FROM smoke_signals.safety_adults a WHERE a.subject=s AND a.expires_at>statement_timestamp())
 AND EXISTS(SELECT 1 FROM smoke_signals.safety_ad_policy p WHERE p.campaign=c AND p.expires_at>statement_timestamp())
$$;
CREATE OR REPLACE FUNCTION smoke_signals.safety_warning(t uuid)
RETURNS text LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT CASE WHEN EXISTS(SELECT 1 FROM smoke_signals.safety_actions a WHERE a.target_kind='publication' AND a.target_id=t::text AND NOT a.lifted AND (a.expires_at IS NULL OR a.expires_at>statement_timestamp()) AND a.kind IN ('warn','adult')) THEN 'Moderation advisory: sensitive content' ELSE '' END
$$;

-- The precise independently approved sponsored creative is bound to its
-- existing canonical digest. Neither local staff nor an ad account can approve it.
ALTER TABLE smoke_signals.safety_ad_policy ADD COLUMN IF NOT EXISTS creative_digest text CHECK(creative_digest ~ '^0x[0-9a-f]{64}$');
CREATE OR REPLACE FUNCTION smoke_signals.safety_creative_allowed(s text,c text,d text)
RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path=pg_catalog,smoke_signals AS $$
 SELECT smoke_signals.safety_ad_allowed(s,c) AND EXISTS(SELECT 1 FROM smoke_signals.safety_ad_policy a WHERE a.campaign=c AND a.creative_digest=d AND a.expires_at>statement_timestamp())
$$;

CREATE TABLE IF NOT EXISTS smoke_signals.safety_legal_hold(
 case_id uuid PRIMARY KEY REFERENCES smoke_signals.safety_cases(id),
 expires_at timestamptz NOT NULL,
 commitment text NOT NULL CHECK(commitment ~ '^[0-9a-f]{64}$')
);

-- Reapply constraints for earlier SS-14 development migrations.
ALTER TABLE smoke_signals.safety_evidence DROP CONSTRAINT IF EXISTS safety_evidence_kind_check;
ALTER TABLE smoke_signals.safety_evidence ADD CONSTRAINT safety_evidence_kind_check CHECK(kind IN ('report','appeal','decision','resolution'));
ALTER TABLE smoke_signals.safety_audit DROP CONSTRAINT IF EXISTS safety_audit_action_check;
ALTER TABLE smoke_signals.safety_audit ADD CONSTRAINT safety_audit_action_check CHECK(action IN ('report','assign','decide','emergency','appeal','resolve','evidence-read','context-read'));

CREATE INDEX IF NOT EXISTS ss_safety_social_rate ON smoke_signals.social_commands(actor,recorded_at);
