ALTER TABLE produk
ADD COLUMN maksimal_order_produk SMALLINT NOT NULL DEFAULT 100
    CHECK (maksimal_order_produk > 0),
ADD COLUMN deleted_at TIMESTAMPTZ(0);