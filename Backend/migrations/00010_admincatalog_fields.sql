-- +goose Up
-- Data tampilan katalog yang dibutuhkan frontend (gambar, platform, label ID, kategori nominal, harga coret).
-- Tidak memakai kolom nullable: string kosong / 0 berarti "tidak ada".
ALTER TABLE games
    ADD COLUMN publisher  VARCHAR(100) NOT NULL DEFAULT '',
    ADD COLUMN platform   VARCHAR(20)  NOT NULL DEFAULT 'Mobile'
                          CHECK (platform IN ('Mobile', 'PC', 'Mobile / PC')),
    ADD COLUMN image_url  VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN id_label   VARCHAR(30)  NOT NULL DEFAULT 'ID Pemain',
    ADD COLUMN zone_label VARCHAR(30)  NOT NULL DEFAULT '',   -- kosong = game tidak butuh ID Zona
    ADD COLUMN popular    BOOLEAN      NOT NULL DEFAULT FALSE;

ALTER TABLE products
    ADD COLUMN category  VARCHAR(50) NOT NULL DEFAULT 'Top Up',
    ADD COLUMN old_price BIGINT      NOT NULL DEFAULT 0 CHECK (old_price >= 0);  -- 0 = tanpa harga coret

-- +goose Down
ALTER TABLE products DROP COLUMN IF EXISTS old_price, DROP COLUMN IF EXISTS category;
ALTER TABLE games
    DROP COLUMN IF EXISTS popular, DROP COLUMN IF EXISTS zone_label, DROP COLUMN IF EXISTS id_label,
    DROP COLUMN IF EXISTS image_url, DROP COLUMN IF EXISTS platform, DROP COLUMN IF EXISTS publisher;