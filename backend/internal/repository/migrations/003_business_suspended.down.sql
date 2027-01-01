UPDATE subscriptions SET status = 'suspended'
WHERE business_id IN (SELECT id FROM businesses WHERE suspended);

ALTER TABLE businesses DROP COLUMN IF EXISTS suspended;
