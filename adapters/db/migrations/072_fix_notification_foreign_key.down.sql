
-- Restore the original foreign key constraint.
-- This does not remove fk_user.

ALTER TABLE notifications
ADD CONSTRAINT notifications_user_id_fkey
FOREIGN KEY (user_id)
REFERENCES users(id);
