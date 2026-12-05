CREATE TABLE pembayaran (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    pesanan_id BIGINT NOT NULL
        REFERENCES pesanan(id) ON DELETE RESTRICT,

    -- Identitas transaksi Midtrans
    order_id VARCHAR(100) NOT NULL UNIQUE,
    transaction_id VARCHAR(100),

    -- Informasi pembayaran umum
    payment_type VARCHAR(50),
    transaction_status VARCHAR(30) NOT NULL DEFAULT 'pending',
    fraud_status VARCHAR(30),

    gross_amount NUMERIC(12, 2) NOT NULL
        CHECK (gross_amount >= 0),

    status_code VARCHAR(10),
    status_message TEXT,

    -- Informasi waktu transaksi
    transaction_time TIMESTAMP,
    settlement_time TIMESTAMP,
    expiry_time TIMESTAMP,

    -- Detail spesifik metode pembayaran
    payment_details JSONB NOT NULL DEFAULT '{}'::jsonb,

    -- Timestamp
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Index relasi pesanan
CREATE INDEX idx_pembayaran_pesanan_id
ON pembayaran(pesanan_id);

-- Index ID transaksi Midtrans
CREATE INDEX idx_pembayaran_transaction_id
ON pembayaran(transaction_id);

-- Index status transaksi
CREATE INDEX idx_pembayaran_transaction_status
ON pembayaran(transaction_status);

-- Index metode pembayaran
CREATE INDEX idx_pembayaran_payment_type
ON pembayaran(payment_type);