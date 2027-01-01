-- Suspension belongs to the business: a business without a subscription can be suspended too.
ALTER TABLE businesses ADD COLUMN IF NOT EXISTS suspended BOOLEAN NOT NULL DEFAULT false;

UPDATE businesses SET suspended = true
WHERE EXISTS (SELECT 1 FROM subscriptions s WHERE s.business_id = businesses.id AND s.status = 'suspended');

UPDATE subscriptions SET status = 'active' WHERE status = 'suspended';
