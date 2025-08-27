-- name: CreateContact :one
INSERT INTO "Contact" (
    id,
    customer_id,
    staff_id,
    phone,
    mail,
    fax
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetContact :one
SELECT * FROM "Contact" WHERE id = $1 LIMIT 1;

-- name: ListContacts :many
SELECT * FROM "Contact"
WHERE customer_id = $1
ORDER BY created_at DESC
LIMIT $2
OFFSET $3;