ALTER TABLE produk
ADD COLUMN estimasi_waktu_pembuatan SMALLINT NOT NULL DEFAULT 0,
ADD COLUMN diskon SMALLINT NOT NULL DEFAULT 0,
ADD COLUMN harga_awal INTEGER NOT NULL DEFAULT 0,
ADD COLUMN terjual BIGINT NOT NULL DEFAULT 0;

ALTER TABLE produk
ADD CONSTRAINT produk_estimasi_waktu_check
CHECK (estimasi_waktu_pembuatan >= 0),
ADD CONSTRAINT produk_diskon_check
CHECK (diskon BETWEEN 0 AND 100),
ADD CONSTRAINT produk_harga_awal_check
CHECK (harga_awal >= 0),
ADD CONSTRAINT produk_terjual_check
CHECK (terjual >= 0);