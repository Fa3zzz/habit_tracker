-- name: CreateHabit :one
INSERT INTO habits (user_id, name, description, created_at, current_streak, longest_streak, last_checkin_date)
values ( $1, $2, $3, CURRENT_TIMESTAMP, 0, 0, NULL )
RETURNING *;

-- name: GetHabitByID :one
SELECT * FROM habits WHERE id = $1;

-- name: IncresseHabitStreak :one
UPDATE habits
SET current_streak = current_streak + 1,
    longest_streak = CASE
                        WHEN current_streak + 1 > longest_streak THEN current_streak + 1
                        ELSE longest_streak
                    END,
    last_checkin_date = CURRENT_DATE
WHERE id = $1
RETURNING *;

-- name: GetHabitsByUserID :many
SELECT * FROM habits WHERE user_id = $1 ORDER BY created_at DESC;

-- name: DeleteHabitByID :one
DELETE FROM habits WHERE id = $1 RETURNING *;