
DROP TRIGGER IF EXISTS update_subscriptions_updated_at ON subscriptions;


DROP FUNCTION IF EXISTS update_updated_at_column();


DROP INDEX IF EXISTS idx_user_id;
DROP INDEX IF EXISTS idx_service_name;
DROP INDEX IF EXISTS idx_dates;


DROP TABLE IF EXISTS subscriptions;

