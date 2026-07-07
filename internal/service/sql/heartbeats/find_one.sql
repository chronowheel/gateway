SELECT
    id,
    created_at,
    updated_at,
    project_id,
    title,
    is_paused,
    schedule_format,
    schedule_value
FROM
    heartbeats
WHERE
    id = $1
