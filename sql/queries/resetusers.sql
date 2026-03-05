-- name: ResetUsers :exec
TRUNCATE users RESTART IDENTITY CASCADE;
