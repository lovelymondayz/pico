-- 002 creates an admin with a password that is public in this repository. Make that login unusable,
-- but only while the hash is still the seeded one: a password that was changed stays.
-- '!' matches no password. The first admin comes from ADMIN_EMAIL and ADMIN_PASSWORD at start.
UPDATE users SET password_hash = '!'
WHERE role = 'admin' AND password_hash = '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy';
