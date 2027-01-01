CREATE TABLE pb_reviews(
  id text PRIMARY KEY, case_id text NOT NULL, actor text NOT NULL,
  operation text NOT NULL, stamp bigint NOT NULL, reason text NOT NULL,
  CHECK(length(reason)<=600)
);
CREATE INDEX pb_case_history ON pb_reviews(case_id, stamp);
CREATE INDEX pb_report_rate ON pb_reviews(actor, operation, stamp);
