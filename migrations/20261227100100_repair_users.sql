-- +goose Up
-- Google sign-in used to save users without a role or status.
UPDATE users SET role_id = (SELECT id FROM roles WHERE name = 'passenger') WHERE role_id IS NULL;
UPDATE users SET status = 'active' WHERE status = '';

-- Same rule as utils.NormalizePhone. A number that already has a +84 account is left as it is.
UPDATE users u SET phone = '+84' || substr(u.phone, 2)
WHERE u.phone ~ '^0[0-9]{9}$' AND NOT EXISTS (SELECT 1 FROM users o WHERE o.phone = '+84' || substr(u.phone, 2));
UPDATE users u SET phone = '+' || u.phone
WHERE u.phone ~ '^84[0-9]{9}$' AND NOT EXISTS (SELECT 1 FROM users o WHERE o.phone = '+' || u.phone);

-- +goose Down
-- Data repair only, nothing to undo.
SELECT 1;
