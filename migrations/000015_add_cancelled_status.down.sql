-- Hapus data timeline cancelled terlebih dahulu
DELETE FROM status_timeline
WHERE status = 'cancelled';

-- Hapus pesanan dengan status cancelled
-- (Opsional: sesuaikan jika data cancelled perlu dipertahankan)
DELETE FROM pesanan
WHERE status = 'cancelled';

-- Kembalikan constraint pesanan
ALTER TABLE pesanan
DROP CONSTRAINT pesanan_status_check;

ALTER TABLE pesanan
ADD CONSTRAINT pesanan_status_check
CHECK (
    status IN (
        'pending_payment',
        'paid',
        'cooking',
        'served',
        'confirmed'
    )
);

-- Kembalikan constraint timeline
ALTER TABLE status_timeline
DROP CONSTRAINT timeline_status_check;

ALTER TABLE status_timeline
ADD CONSTRAINT timeline_status_check
CHECK (
    status IN (
        'pending_payment',
        'paid',
        'cooking',
        'served',
        'confirmed'
    )
);