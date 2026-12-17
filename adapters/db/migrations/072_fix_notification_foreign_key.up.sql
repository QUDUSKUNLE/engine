
-- Remove redundant foreign key constraint.
-- Preserve fk_user with ON DELETE CASCADE.

ALTER TABLE notifications
DROP CONSTRAINT IF EXISTS notifications_user_id_fkey;
