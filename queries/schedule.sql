-- сохранить группу
-- name: CreateGroup :one
INSERT INTO groups (name)
VALUES ($1)
ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
RETURNING id, name, created_at;

-- все пары нужной группы
-- name: GetScheduleByGroup :many
SELECT * FROM lessons
WHERE group_id = $1
ORDER BY start_time;

-- добавить пару
-- name: InsertLesson :exec
INSERT INTO lessons (group_id, title, teacher, room, start_time, type_lesson)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (group_id, start_time) DO NOTHING;

-- получение расписания для пользователя
-- name: GetScheduleByGroupName :many
SELECT l.id, l.group_id, l.title, l.teacher, l.room, l.start_time, l.type_lesson
FROM lessons l
JOIN groups g ON l.group_id = g.id
WHERE g.name = $1
ORDER BY l.start_time;