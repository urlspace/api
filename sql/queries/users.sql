-- name: GetPublicUser :many
SELECT u.display_name,
    c.id AS collection_id,
    c.name AS collection_name,
    c.slug AS collection_slug,
    c.description AS collection_description,
    c.created_at AS collection_created_at,
    c.updated_at AS collection_updated_at
FROM users u
LEFT JOIN collections c ON c.user_id = u.id AND c.public = TRUE AND c.password IS NULL
WHERE u.username = $1
    AND (u.is_unlimited = TRUE OR u.is_admin = TRUE)
ORDER BY c.name, c.id;

-- name: GetUserById :one
SELECT * FROM users
WHERE
    id
    =
    $1
LIMIT 1;

-- name: GetUserStats :one
SELECT
    (SELECT count(*) FROM links WHERE links.user_id = $1) AS links_count,
    (SELECT count(*) FROM collections WHERE collections.user_id = $1) AS collections_count,
    (SELECT count(*) FROM tags WHERE tags.user_id = $1) AS tags_count;

-- name: GetUserByEmailVerificationTokenHash :one
SELECT * FROM users
WHERE
    email_verification_token_hash
    =
    $1
LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE
    email
    =
    $1
LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY created_at;

-- name: CreateUser :one
INSERT INTO users (
    email,
    email_verified,
    email_verification_token_hash,
    email_verification_token_expires_at,
    password,
    username,
    display_name,
    is_admin,
    is_unlimited
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: VerifyUser :one
UPDATE users
SET
    email_verified = TRUE,
    email_verification_token_hash = NULL,
    email_verification_token_expires_at = NULL
WHERE id = $1
RETURNING *;

-- name: UpdateVerificationToken :one
UPDATE users
SET
    email_verification_token_hash = $2,
    email_verification_token_expires_at = $3
WHERE id = $1
RETURNING *;

-- name: GetUserByPasswordResetTokenHash :one
SELECT * FROM users
WHERE password_reset_token_hash = $1
LIMIT 1;

-- name: UpdatePasswordResetToken :one
UPDATE users
SET
    password_reset_token_hash = $2,
    password_reset_token_expires_at = $3
WHERE id = $1
RETURNING *;

-- name: UpdateUserDisplayName :one
UPDATE users
SET
    display_name = $2
WHERE id = $1
RETURNING *;

-- name: LockUserById :one
SELECT id FROM users
WHERE id = $1
FOR UPDATE;

-- name: UpdateUserIsUnlimited :one
UPDATE users
SET
    is_unlimited = $2
WHERE id = $1
RETURNING *;

-- name: UpdateUserUsername :one
UPDATE users
SET
    username = $2
WHERE id = $1
RETURNING *;

-- name: SetPendingEmail :one
UPDATE users
SET
    email_new = $2,
    email_new_code_hash = $3,
    email_new_code_hash_expires_at = $4
WHERE id = $1
RETURNING *;

-- name: GetUserByIdAndEmailNewCodeHash :one
SELECT * FROM users
WHERE id = $1 AND email_new_code_hash = $2
LIMIT 1;

-- name: ConfirmEmailChange :one
UPDATE users
SET
    email = email_new,
    email_verified = TRUE,
    email_new = NULL,
    email_new_code_hash = NULL,
    email_new_code_hash_expires_at = NULL
WHERE id = $1
RETURNING *;

-- name: ResetUserPassword :one
UPDATE users
SET
    password = $2,
    password_reset_token_hash = NULL,
    password_reset_token_expires_at = NULL,
    email_verified = TRUE,
    email_verification_token_hash = NULL,
    email_verification_token_expires_at = NULL
WHERE id = $1
RETURNING *;

-- name: UpdateUserPassword :one
UPDATE users
SET password = $2
WHERE id = $1
RETURNING *;

-- name: DeleteUser :one
DELETE FROM users
WHERE id = $1
RETURNING *;

-- Unverified users can't sign in, so ON DELETE CASCADE has nothing of value to remove.
-- name: DeleteUnverifiedUsers :execrows
DELETE FROM users
WHERE email_verified = FALSE
    AND email_verification_token_expires_at < sqlc.arg('expired_before')::timestamptz;

-- name: ClearExpiredEmailChanges :execrows
UPDATE users
SET
    email_new = NULL,
    email_new_code_hash = NULL,
    email_new_code_hash_expires_at = NULL
WHERE email_new_code_hash_expires_at < now();

-- name: ClearExpiredPasswordResets :execrows
UPDATE users
SET
    password_reset_token_hash = NULL,
    password_reset_token_expires_at = NULL
WHERE password_reset_token_expires_at < now();
