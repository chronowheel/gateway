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

func TestProjectsImpl_Integration(t *testing.T) {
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
			created_at TIMESTAMP WITH TIME ZONE NOT NULL,
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
			title TEXT NOT NULL
		);
	`)
	require.NoError(t, err)

	repo := &service.ProjectsImpl{DB: db}

	t.Run("Lifecycle: Create, Find, Update, FindMany, and Delete", func(t *testing.T) {
		project := &service.ProjectModel{
			Title: "Initial Project Name",
		}

		err := repo.CreateOne(t.Context(), project)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, project.ID, "Database instantiation must produce a valid UUID")
		require.False(t, project.CreatedAt.IsZero())

		found, err := repo.FindOne(t.Context(), project.ID)
		require.NoError(t, err)
		require.Equal(t, project.ID, found.ID)
		require.Equal(t, "Initial Project Name", found.Title)

		found.Title = "Updated Chronowheel Project"
		err = repo.UpdateOne(t.Context(), found)
		require.NoError(t, err)

		updatedCheck, err := repo.FindOne(t.Context(), project.ID)
		require.NoError(t, err)
		require.Equal(t, "Updated Chronowheel Project", updatedCheck.Title)

		allProjects, err := repo.FindMany(t.Context())
		require.NoError(t, err)
		require.NotEmpty(t, allProjects)

		var matchFound bool
		for _, p := range allProjects {
			if p.ID == project.ID {
				matchFound = true
				require.Equal(t, "Updated Chronowheel Project", p.Title)
			}
		}
		require.True(t, matchFound, "Created project should have been caught in FindMany slice query")

		err = repo.DeleteOne(t.Context(), project.ID)
		require.NoError(t, err)

		_, err = repo.FindOne(t.Context(), project.ID)
		require.ErrorIs(t, err, service.ErrProjectNotFound)

		err = repo.UpdateOne(t.Context(), found)
		require.ErrorIs(t, err, service.ErrProjectNotFound)

		err = repo.DeleteOne(t.Context(), project.ID)
		require.ErrorIs(t, err, service.ErrProjectNotFound)
	})

	t.Run("FindMany returns empty slice cleanly when table is empty", func(t *testing.T) {
		_, err := db.Exec("DELETE FROM projects")
		require.NoError(t, err)

		res, err := repo.FindMany(t.Context())
		require.NoError(t, err)
		require.Nil(t, res)
	})
}
