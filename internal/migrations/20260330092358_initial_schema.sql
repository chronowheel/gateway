-- +goose Up
CREATE TYPE user_status_kind AS ENUM ('active','suspended');

CREATE TABLE IF NOT EXISTS users (
  id VARCHAR(36) PRIMARY KEY,
  created_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
  updated_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
  email VARCHAR(255) NOT NULL,
  password_hash VARCHAR(60) NOT NULL,
  status user_status_kind NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS udx_users_email ON users(email);

CREATE TABLE IF NOT EXISTS projects (
  id VARCHAR(36) PRIMARY KEY,
  created_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
  updated_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
  title VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS project_user_roles (
  user_id VARCHAR(36) NOT NULL,
  project_id VARCHAR(36) NOT NULL,
  created_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
  updated_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
  access VARCHAR(16) NOT NULL,
  PRIMARY KEY(user_id, project_id),
  FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
  FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS project_keys (
    project_id VARCHAR(36) NOT NULL,
    variant VARCHAR(16) NOT NULL,
    created_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    hash VARCHAR(36) NOT NULL,
    PRIMARY KEY(project_id, variant),
    FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS udx_project_keys_hash ON project_keys(hash);

CREATE TYPE schedule_kind AS ENUM ('cron','interval');

CREATE TABLE IF NOT EXISTS heartbeats (
    id VARCHAR(36) PRIMARY KEY,
    created_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
    project_id VARCHAR(36) NOT NULL,
    title VARCHAR(128) NOT NULL,
    is_paused BOOLEAN NOT NULL,
    schedule_format schedule_kind NOT NULL,
    schedule_value VARCHAR(128) NOT NULL,
    FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_heartbeats_project_id ON heartbeats(project_id);

CREATE TABLE IF NOT EXISTS channels (
    id VARCHAR(36) PRIMARY KEY,
    project_id VARCHAR(36) NOT NULL,
    status VARCHAR(16) NOT NULL,
    config TEXT NOT NULL,
    FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_channels_project_id ON channels(project_id);

CREATE TABLE IF NOT EXISTS checks_channels (
    check_id VARCHAR(36) NOT NULL,
    channel_id VARCHAR(36) NOT NULL,
    PRIMARY KEY(check_id, channel_id)
);

-- +goose Down
DROP TABLE users;
