ALTER TABLE appointments
ALTER COLUMN status TYPE TEXT
USING status::text;
