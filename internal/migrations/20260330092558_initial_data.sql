-- +goose Up
INSERT INTO users (id, created_at, updated_at, email, password_hash, status) VALUES (
    '6407d5ab-c6da-4aae-9c34-f2fea5ea673b',
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP,
    'admin@localhost',
    '$2a$10$.iX0AKdV1FRjguc6RsWp0ukcEdugyWz45a65UtZBatvMXFBBSgwt6',
    'active'
);

-- +goose Down
DELETE FROM users WHERE id = '6407d5ab-c6da-4aae-9c34-f2fea5ea673b';
