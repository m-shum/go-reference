CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS listings (
    id UUID PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2),
    category VARCHAR(50) NOT NULL,
    status VARCHAR(20) DEFAULT 'Inactive',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);


CREATE OR REPLACE FUNCTION listing_before_insert_set_deleted_at()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'Deleted' THEN
        NEW.deleted_at := now();
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


CREATE TRIGGER listing_set_deleted_at_on_insert
BEFORE INSERT ON listings
FOR EACH ROW
EXECUTE PROCEDURE listing_before_insert_set_deleted_at();


CREATE OR REPLACE FUNCTION update_modified_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at := now();
    IF NEW.status = 'Deleted' AND OLD.status IS DISTINCT FROM 'Deleted' THEN
        NEW.deleted_at := now();
    ELSIF NEW.status IS DISTINCT FROM 'Deleted' THEN
        NEW.deleted_at := NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;


CREATE TRIGGER update_listing_modtime
BEFORE UPDATE ON listings
FOR EACH ROW
EXECUTE PROCEDURE update_modified_column();
