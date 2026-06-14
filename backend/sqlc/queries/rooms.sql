-- name: CreateRoom :one
INSERT INTO rooms (name, code, host_id, video_url)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetRoomByID :one
SELECT * FROM rooms WHERE id = $1;

-- name: GetRoomByCode :one
SELECT * FROM rooms WHERE code = $1;

-- name: UpdateRoomVideoURL :one
UPDATE rooms SET video_url = $2 WHERE id = $1 RETURNING *;

-- name: AddRoomMember :exec
INSERT INTO room_members (room_id, user_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: IsRoomMember :one
SELECT EXISTS(
    SELECT 1 FROM room_members WHERE room_id = $1 AND user_id = $2
) AS is_member;

-- name: GetRoomMembers :many
SELECT u.id, u.username, u.email, u.created_at
FROM users u
JOIN room_members rm ON rm.user_id = u.id
WHERE rm.room_id = $1;

-- name: CreateRoomMessage :one
INSERT INTO room_messages (room_id, user_id, text)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetRoomMessages :many
SELECT * FROM room_messages
WHERE room_id = $1
ORDER BY created_at ASC
LIMIT $2;
