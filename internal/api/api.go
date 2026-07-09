package api

import (
	"context"
	"errors"
	"fmt"

	"github.com/chronowheel/gateway/internal/service"
)

type StrictServer struct {
	AuthSvc       *service.Auth
	ProjectSvc    *service.Projects
	HeartbeatsSvc *service.Heartbeats
}

func (s *StrictServer) PostLogin(
	ctx context.Context,
	request PostLoginRequestObject,
) (PostLoginResponseObject, error) {
	token, err := s.AuthSvc.Login(ctx, request.Body.Email, request.Body.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return PostLogin401JSONResponse{
				Message: "Invalid credentials",
			}, nil
		}

		return PostLogin500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return PostLogin200JSONResponse{
		Token: token,
	}, nil
}

func (s *StrictServer) PostProjects(
	ctx context.Context,
	request PostProjectsRequestObject,
) (PostProjectsResponseObject, error) {
	model := service.ProjectModel{
		Title: request.Body.Title,
	}

	if err := s.ProjectSvc.CreateOne(ctx, &model); err != nil {
		return PostProjects500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return PostProjects200JSONResponse{
		ID: model.ID,
	}, nil
}

func (s *StrictServer) GetProjectsID(
	ctx context.Context,
	request GetProjectsIDRequestObject,
) (GetProjectsIDResponseObject, error) {
	result, err := s.ProjectSvc.FindOne(ctx, request.ID)
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return GetProjectsID404JSONResponse{
				Message: fmt.Sprintf("Project %s not found", request.ID.String()),
			}, nil
		}

		return GetProjectsID500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return GetProjectsID200JSONResponse{
		ID:        result.ID,
		Title:     result.Title,
		CreatedAt: result.CreatedAt,
		UpdatedAt: result.UpdatedAt,
	}, nil
}

func (s *StrictServer) GetProjects(
	ctx context.Context,
	_ GetProjectsRequestObject,
) (GetProjectsResponseObject, error) {
	result, err := s.ProjectSvc.FindMany(ctx)
	if err != nil {
		return GetProjects500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	items := make([]Project, 0, len(result))
	for _, item := range result {
		items = append(items, Project{
			ID:        item.ID,
			Title:     item.Title,
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		})
	}

	return GetProjects200JSONResponse(items), nil
}

func (s *StrictServer) DeleteProjectsID(
	ctx context.Context,
	request DeleteProjectsIDRequestObject,
) (DeleteProjectsIDResponseObject, error) {
	if err := s.ProjectSvc.DeleteOne(ctx, request.ID); err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return DeleteProjectsID404JSONResponse{
				Message: fmt.Sprintf("Project %s not found", request.ID.String()),
			}, nil
		}

		return DeleteProjectsID500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return DeleteProjectsID200Response{}, nil
}

func (s *StrictServer) PatchProjectsID(
	ctx context.Context,
	request PatchProjectsIDRequestObject,
) (PatchProjectsIDResponseObject, error) {
	model := service.ProjectModel{
		ID:    request.ID,
		Title: request.Body.Title,
	}

	if err := s.ProjectSvc.UpdateOne(ctx, model); err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return PatchProjectsID404JSONResponse{
				Message: fmt.Sprintf("Project %s not found", request.ID.String()),
			}, nil
		}

		return PatchProjectsID500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return PatchProjectsID200Response{}, nil
}

func (s *StrictServer) PostHeartbeats(
	ctx context.Context,
	request PostHeartbeatsRequestObject,
) (PostHeartbeatsResponseObject, error) {
	result, err := s.HeartbeatsSvc.CreateOne(ctx, &service.HeartbeatModel{
		ProjectID:      request.Body.ProjectID,
		Title:          request.Body.Title,
		IsPaused:       false,
		ScheduleFormat: service.ScheduleKind(request.Body.ScheduleFormat),
		ScheduleValue:  request.Body.ScheduleValue,
	})
	if err != nil {
		return PostHeartbeats500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return PostHeartbeats200JSONResponse{
		ID: result.ID,
	}, nil
}

func (s *StrictServer) GetHeartbeats(
	ctx context.Context,
	_ GetHeartbeatsRequestObject,
) (GetHeartbeatsResponseObject, error) {
	result, err := s.HeartbeatsSvc.FindMany(ctx)
	if err != nil {
		return GetHeartbeats500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	items := make([]Heartbeat, 0, len(result))
	for _, item := range result {
		items = append(items, Heartbeat{
			ID:             item.ID,
			ProjectID:      item.ProjectID,
			Title:          item.Title,
			IsPaused:       item.IsPaused,
			ScheduleFormat: ScheduleKind(item.ScheduleFormat),
			ScheduleValue:  item.ScheduleValue,
		})
	}

	return GetHeartbeats200JSONResponse(items), nil
}

func (s *StrictServer) GetHeartbeatsID(
	ctx context.Context,
	request GetHeartbeatsIDRequestObject,
) (GetHeartbeatsIDResponseObject, error) {
	result, err := s.HeartbeatsSvc.FindOne(ctx, request.ID)
	if err != nil {
		if errors.Is(err, service.ErrHeartbeatNotFound) {
			return GetHeartbeatsID404JSONResponse{
				Message: fmt.Sprintf("Heartbeat %s not found", request.ID.String()),
			}, nil
		}

		return GetHeartbeatsID500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return GetHeartbeatsID200JSONResponse{
		ID:             result.ID,
		ProjectID:      result.ProjectID,
		Title:          result.Title,
		IsPaused:       result.IsPaused,
		ScheduleFormat: ScheduleKind(result.ScheduleFormat),
		ScheduleValue:  result.ScheduleValue,
	}, nil
}

func (s *StrictServer) DeleteHeartbeatsID(
	ctx context.Context,
	request DeleteHeartbeatsIDRequestObject,
) (DeleteHeartbeatsIDResponseObject, error) {
	if err := s.HeartbeatsSvc.DeleteOne(ctx, request.ID); err != nil {
		if errors.Is(err, service.ErrHeartbeatNotFound) {
			return DeleteHeartbeatsID404JSONResponse{
				Message: fmt.Sprintf("Heartbeat %s not found", request.ID.String()),
			}, nil
		}

		return DeleteHeartbeatsID500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return DeleteHeartbeatsID200Response{}, nil
}
