-- +goose Up
-- Voucher bisa bernilai nominal (discount > 0, percent = 0) ATAU persen
-- (percent 1-100, max_discount > 0, discount = 0). min_amount = minimal nilai pembelian.
ALTER TABLE vouchers
    ADD COLUMN percent      INT    NOT NULL DEFAULT 0 CHECK (percent BETWEEN 0 AND 100),
    ADD COLUMN max_discount BIGINT NOT NULL DEFAULT 0 CHECK (max_discount >= 0),
    ADD COLUMN min_amount   BIGINT NOT NULL DEFAULT 0 CHECK (min_amount >= 0);

ALTER TABLE vouchers ALTER COLUMN discount SET DEFAULT 0;
ALTER TABLE vouchers DROP CONSTRAINT IF EXISTS vouchers_discount_check;
ALTER TABLE vouchers ADD CONSTRAINT vouchers_rule_check CHECK (
    (percent = 0 AND discount > 0)
    OR (percent > 0 AND discount = 0 AND max_discount > 0)
);

-- +goose Down
ALTER TABLE vouchers DROP CONSTRAINT IF EXISTS vouchers_rule_check;
UPDATE vouchers SET discount = max_discount WHERE percent > 0;
ALTER TABLE vouchers ALTER COLUMN discount DROP DEFAULT;
ALTER TABLE vouchers ADD CONSTRAINT vouchers_discount_check CHECK (discount > 0);
ALTER TABLE vouchers
    DROP COLUMN IF EXISTS min_amount, DROP COLUMN IF EXISTS max_discount, DROP COLUMN IF EXISTS percent;