package api_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/chronowheel/gateway/internal/api"
	"github.com/chronowheel/gateway/internal/service"
)

type (
	mockAuthService struct {
		mock.Mock
	}

	mockProjectsService struct {
		mock.Mock
	}
)

func (m *mockAuthService) Login(ctx context.Context, email, password string) (string, error) {
	args := m.Called(ctx, email, password)
	return args.String(0), args.Error(1)
}

func (m *mockProjectsService) CreateOne(ctx context.Context, model *service.ProjectModel) error {
	args := m.Called(ctx, model)
	return args.Error(0)
}

func (m *mockProjectsService) FindOne(ctx context.Context, id uuid.UUID) (*service.ProjectModel, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.ProjectModel), args.Error(1)
}

func (m *mockProjectsService) FindMany(ctx context.Context) ([]*service.ProjectModel, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*service.ProjectModel), args.Error(1)
}

func (m *mockProjectsService) DeleteOne(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *mockProjectsService) UpdateOne(ctx context.Context, model *service.ProjectModel) error {
	args := m.Called(ctx, model)
	return args.Error(0)
}

func TestStrictServer_PostLogin(t *testing.T) {
	t.Run("success - returns 200 with JWT token", func(t *testing.T) {
		mockAuth := new(mockAuthService)
		mockAuth.On("Login", mock.Anything, "user@example.com", "securepass").
			Return("mocked-jwt-string", nil)

		server := &api.StrictServer{
			AuthSvc: mockAuth,
		}

		req := api.PostLoginRequestObject{
			Body: &api.PostLoginJSONRequestBody{
				Email:    "user@example.com",
				Password: "securepass",
			},
		}

		resp, err := server.PostLogin(context.Background(), req)
		require.NoError(t, err)

		typedResp, ok := resp.(api.PostLogin200JSONResponse)
		require.True(t, ok, "Expected PostLogin200JSONResponse structural type")
		require.Equal(t, "mocked-jwt-string", typedResp.Token)
		mockAuth.AssertExpectations(t)
	})

	t.Run("failure - invalid credentials returns 401", func(t *testing.T) {
		mockAuth := new(mockAuthService)
		mockAuth.On("Login", mock.Anything, "bad@example.com", "wrong").
			Return("", service.ErrInvalidCredentials)

		server := &api.StrictServer{
			AuthSvc: mockAuth,
		}

		req := api.PostLoginRequestObject{
			Body: &api.PostLoginJSONRequestBody{
				Email:    "bad@example.com",
				Password: "wrong",
			},
		}

		resp, err := server.PostLogin(context.Background(), req)
		require.NoError(t, err)

		typedResp, ok := resp.(api.PostLogin401JSONResponse)
		require.True(t, ok, "Expected PostLogin401JSONResponse structural type")
		require.Equal(t, "Invalid credentials", typedResp.Message)
		mockAuth.AssertExpectations(t)
	})

	t.Run("failure - generic internal error returns 500", func(t *testing.T) {
		mockAuth := new(mockAuthService)
		mockAuth.On("Login", mock.Anything, "user@example.com", "pass").
			Return("", errors.New("db disconnect"))

		server := &api.StrictServer{
			AuthSvc: mockAuth,
		}

		req := api.PostLoginRequestObject{
			Body: &api.PostLoginJSONRequestBody{
				Email:    "user@example.com",
				Password: "pass",
			},
		}

		resp, err := server.PostLogin(context.Background(), req)
		require.NoError(t, err)

		typedResp, ok := resp.(api.PostLogin500JSONResponse)
		require.True(t, ok, "Expected PostLogin500JSONResponse structural type")
		require.Contains(t, typedResp.Message, "Unexpected error: db disconnect")
		mockAuth.AssertExpectations(t)
	})
}

func TestStrictServer_GetProjectsID(t *testing.T) {
	projectID := uuid.New()
	now := time.Now()

	tests := []struct {
		name         string
		setupMock    func(m *mockProjectsService)
		expectedType interface{}
		assertBody   func(t *testing.T, resp interface{})
	}{
		{
			name: "success - returns 200 and maps model fields correctly",
			setupMock: func(m *mockProjectsService) {
				m.On("FindOne", mock.Anything, projectID).Return(&service.ProjectModel{
					ID:        projectID,
					Title:     "Chronowheel Dashboard",
					CreatedAt: now,
					UpdatedAt: now,
				}, nil)
			},
			expectedType: api.GetProjectsID200JSONResponse{},
			assertBody: func(t *testing.T, resp interface{}) {
				typed := resp.(api.GetProjectsID200JSONResponse)
				require.Equal(t, projectID, typed.ID)
				require.Equal(t, "Chronowheel Dashboard", typed.Title)
				require.Equal(t, now, typed.CreatedAt)
			},
		},
		{
			name: "failure - not found mapping returns 404",
			setupMock: func(m *mockProjectsService) {
				m.On("FindOne", mock.Anything, projectID).Return(nil, service.ErrProjectNotFound)
			},
			expectedType: api.GetProjectsID404JSONResponse{},
			assertBody: func(t *testing.T, resp interface{}) {
				typed := resp.(api.GetProjectsID404JSONResponse)
				require.Equal(t, "Project "+projectID.String()+" not found", typed.Message)
			},
		},
		{
			name: "failure - arbitrary engineering system error returns 500",
			setupMock: func(m *mockProjectsService) {
				m.On("FindOne", mock.Anything, projectID).Return(nil, errors.New("out of memory"))
			},
			expectedType: api.GetProjectsID500JSONResponse{},
			assertBody: func(t *testing.T, resp interface{}) {
				typed := resp.(api.GetProjectsID500JSONResponse)
				require.Contains(t, typed.Message, "Unexpected error: out of memory")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockProj := new(mockProjectsService)
			tt.setupMock(mockProj)

			server := &api.StrictServer{
				ProjectSvc: mockProj,
			}

			req := api.GetProjectsIDRequestObject{
				ID: projectID,
			}

			resp, err := server.GetProjectsID(context.Background(), req)
			require.NoError(t, err)
			require.IsType(t, tt.expectedType, resp)

			tt.assertBody(t, resp)
			mockProj.AssertExpectations(t)
		})
	}
}
