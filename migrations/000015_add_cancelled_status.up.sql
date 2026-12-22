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
        'confirmed',
        'cancelled'
    )
);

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
        'confirmed',
        'cancelled'
    )
);