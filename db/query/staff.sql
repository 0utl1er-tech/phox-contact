-- name: CreateStaff :one
INSERT INTO "Staff" (
    id,
    customer_id,
    post,
    name,
    sex
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;