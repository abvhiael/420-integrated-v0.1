-- Extend the existing immutable operation ledger; never rewrite a qualified migration.
ALTER TABLE liftd.pay_operations DROP CONSTRAINT pay_operations_kind_check;
ALTER TABLE liftd.pay_operations ADD CONSTRAINT pay_operations_kind_check CHECK(kind IN ('refund','driver','platform','passThrough','development'));
ALTER TABLE liftd.pay_operations DROP CONSTRAINT pay_operations_amount_cents_check;
ALTER TABLE liftd.pay_operations ADD CONSTRAINT pay_operations_amount_cents_check CHECK(amount_cents>0 OR (kind='development' AND amount_cents=0));
