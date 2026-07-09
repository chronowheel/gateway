//go:build integration
// +build integration

package service_test

import (
	"database/sql"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/chronowheel/gateway/internal/service"
)

func TestHeartbeatsImpl_Integration(t *testing.T) {
	pgContainer, err := postgres.Run(
		t.Context(),
		"postgres:16-alpine",
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("test_user"),
		postgres.WithPassword("test_pass"),
		postgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		err := testcontainers.TerminateContainer(pgContainer)
		require.NoError(t, err)
	})

	connStr, err := pgContainer.ConnectionString(t.Context(), "sslmode=disable")
	require.NoError(t, err)

	db, err := sql.Open("postgres", connStr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS projects (
			id UUID PRIMARY KEY,
			title TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS heartbeats (
			id UUID PRIMARY KEY,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL,
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
			project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
			title TEXT NOT NULL,
			is_paused BOOLEAN NOT NULL,
			schedule_format TEXT NOT NULL,
			schedule_value TEXT NOT NULL
		);
	`)
	require.NoError(t, err)

	projectID := uuid.New()
	_, err = db.Exec("INSERT INTO projects (id, title) VALUES ($1, $2)", projectID, "Main Project")
	require.NoError(t, err)

	repo := &service.HeartbeatsImpl{DB: db}

	t.Run("Lifecycle: Create, Find, FindMany, and Delete", func(t *testing.T) {
		inputModel := &service.HeartbeatModel{
			ProjectID:      projectID,
			Title:          "Uptime Check",
			IsPaused:       false,
			ScheduleFormat: service.ScheduleKind("cron"),
			ScheduleValue:  "*/5 * * * *",
		}

		created, err := repo.CreateOne(t.Context(), inputModel)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, created.ID, "Service should assign a unique UUID")
		require.False(t, created.CreatedAt.IsZero())

		found, err := repo.FindOne(t.Context(), created.ID)
		require.NoError(t, err)
		require.Equal(t, created.ID, found.ID)
		require.Equal(t, "Uptime Check", found.Title)
		require.Equal(t, projectID, found.ProjectID)
		require.Equal(t, service.ScheduleKind("cron"), found.ScheduleFormat)

		allHeartbeats, err := repo.FindMany(t.Context())
		require.NoError(t, err)
		require.Len(t, allHeartbeats, 1)
		require.Equal(t, created.ID, allHeartbeats[0].ID)

		err = repo.DeleteOne(t.Context(), created.ID)
		require.NoError(t, err)

		_, err = repo.FindOne(t.Context(), created.ID)
		require.ErrorIs(t, err, service.ErrHeartbeatNotFound)

		err = repo.DeleteOne(t.Context(), created.ID)
		require.ErrorIs(t, err, service.ErrHeartbeatNotFound)
	})

	t.Run("FindMany returns empty slice cleanly when table is empty", func(t *testing.T) {
		// Clean the table to ensure starting empty state
		_, err := db.Exec("DELETE FROM heartbeats")
		require.NoError(t, err)

		results, err := repo.FindMany(t.Context())
		require.NoError(t, err)
		require.Empty(t, results)
	})
}
