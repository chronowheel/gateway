SELECT
    id,
    title,
    created_at,
    updated_at
FROM
    projects
WHERE
    id = $1
