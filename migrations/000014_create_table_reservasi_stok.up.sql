CREATE TABLE reservasi_stok (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pesanan_id BIGINT NOT NULL REFERENCES pesanan(id),
    produk_id BIGINT NOT NULL REFERENCES produk(id),
    quantity SMALLINT NOT NULL CHECK (quantity > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (pesanan_id, produk_id),

    CHECK (status IN ('active', 'converted', 'released'))
);