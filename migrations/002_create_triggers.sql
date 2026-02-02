-- Create notification function
CREATE OR REPLACE FUNCTION notify_trigger()
RETURNS TRIGGER AS $$
DECLARE
    payload JSON;
BEGIN
    payload = json_build_object(
        'event', TG_OP,
        'table', TG_TABLE_NAME,
        'data', row_to_json(NEW),
        'timestamp', CURRENT_TIMESTAMP
    );
    
    PERFORM pg_notify(
        TG_TABLE_NAME || '_events',
        payload::text
    );
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Drop existing triggers if they exist
DROP TRIGGER IF EXISTS users_notify_trigger ON users;
DROP TRIGGER IF EXISTS orders_notify_trigger ON orders;

-- Create triggers
CREATE TRIGGER users_notify_trigger
    AFTER INSERT ON users
    FOR EACH ROW
    EXECUTE FUNCTION notify_trigger();

CREATE TRIGGER orders_notify_trigger
    AFTER INSERT ON orders
    FOR EACH ROW
    EXECUTE FUNCTION notify_trigger();