-- +goose Up
-- Parameter hadiah penawaran. PointExchange hanya menyimpannya; arti "diskon"
-- baru diberikan oleh sync ExchangeIssuesVoucher saat menerbitkan voucher.
ALTER TABLE offers
    ADD COLUMN percent      INT    NOT NULL DEFAULT 0 CHECK (percent BETWEEN 0 AND 100),
    ADD COLUMN max_discount BIGINT NOT NULL DEFAULT 0 CHECK (max_discount >= 0),
    ADD COLUMN min_amount   BIGINT NOT NULL DEFAULT 0 CHECK (min_amount >= 0);

ALTER TABLE offers ALTER COLUMN value SET DEFAULT 0;
-- nama constraint lama tetap offers_discount_check walau kolomnya sudah di-rename jadi value
ALTER TABLE offers DROP CONSTRAINT IF EXISTS offers_discount_check;
ALTER TABLE offers ADD CONSTRAINT offers_rule_check CHECK (
    (percent = 0 AND value > 0)
    OR (percent > 0 AND value = 0 AND max_discount > 0)
);

-- +goose Down
ALTER TABLE offers DROP CONSTRAINT IF EXISTS offers_rule_check;
UPDATE offers SET value = max_discount WHERE percent > 0;
ALTER TABLE offers ALTER COLUMN value DROP DEFAULT;
ALTER TABLE offers ADD CONSTRAINT offers_discount_check CHECK (value > 0);
ALTER TABLE offers
    DROP COLUMN IF EXISTS min_amount, DROP COLUMN IF EXISTS max_discount, DROP COLUMN IF EXISTS percent;