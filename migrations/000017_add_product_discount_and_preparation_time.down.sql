ALTER TABLE produk
DROP CONSTRAINT IF EXISTS produk_estimasi_waktu_check,
DROP CONSTRAINT IF EXISTS produk_diskon_check,
DROP CONSTRAINT IF EXISTS produk_harga_awal_check,
DROP CONSTRAINT IF EXISTS produk_terjual_check;

ALTER TABLE produk
DROP COLUMN IF EXISTS estimasi_waktu_pembuatan,
DROP COLUMN IF EXISTS diskon,
DROP COLUMN IF EXISTS harga_awal,
DROP COLUMN IF EXISTS terjual;