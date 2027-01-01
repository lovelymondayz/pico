-- The counter was never raised on upload. It now enforces the limit per guest, so start from the real number.
UPDATE guests SET photo_count = (
    SELECT COUNT(*) FROM photos p WHERE p.guest_id = guests.id AND p.status = 'active'
);
