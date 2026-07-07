package api

import (
	"context"
	"errors"
	"fmt"

	"github.com/clockwerk-labs/daemon/internal/service"
)

type StrictServer struct {
	AuthSvc       *service.Auth
	ProjectSvc    *service.Projects
	HeartbeatsSvc *service.Heartbeats
}

func (s *StrictServer) PostLogin(ctx context.Context, request PostLoginRequestObject) (PostLoginResponseObject, error) {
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

func (s *StrictServer) PostProjects(ctx context.Context, request PostProjectsRequestObject) (PostProjectsResponseObject, error) {
	model := service.ProjectModel{
		Title: request.Body.Title,
	}

	if err := s.ProjectSvc.CreateOne(ctx, &model); err != nil {
		return PostProjects500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return PostProjects200JSONResponse{
		Id: model.Id,
	}, nil
}

func (s *StrictServer) GetProjectsId(ctx context.Context, request GetProjectsIdRequestObject) (GetProjectsIdResponseObject, error) {
	result, err := s.ProjectSvc.FindOne(ctx, request.Id)
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return GetProjectsId404JSONResponse{
				Message: fmt.Sprintf("Project %s not found", request.Id.String()),
			}, nil
		}

		return GetProjectsId500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return GetProjectsId200JSONResponse{
		Id:        result.Id,
		Title:     result.Title,
		CreatedAt: result.CreatedAt,
		UpdatedAt: result.UpdatedAt,
	}, nil
}

func (s *StrictServer) GetProjects(ctx context.Context, _ GetProjectsRequestObject) (GetProjectsResponseObject, error) {
	result, err := s.ProjectSvc.FindMany(ctx)
	if err != nil {
		return GetProjects500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	items := make([]Project, 0, len(result))
	for _, item := range result {
		items = append(items, Project{
			Id:        item.Id,
			Title:     item.Title,
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		})
	}

	return GetProjects200JSONResponse(items), nil
}

func (s *StrictServer) DeleteProjectsId(ctx context.Context, request DeleteProjectsIdRequestObject) (DeleteProjectsIdResponseObject, error) {
	if err := s.ProjectSvc.DeleteOne(ctx, request.Id); err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return DeleteProjectsId404JSONResponse{
				Message: fmt.Sprintf("Project %s not found", request.Id.String()),
			}, nil
		}

		return DeleteProjectsId500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return DeleteProjectsId200Response{}, nil
}

func (s *StrictServer) PatchProjectsId(ctx context.Context, request PatchProjectsIdRequestObject) (PatchProjectsIdResponseObject, error) {
	model := service.ProjectModel{
		Id:    request.Id,
		Title: request.Body.Title,
	}

	if err := s.ProjectSvc.UpdateOne(ctx, model); err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return PatchProjectsId404JSONResponse{
				Message: fmt.Sprintf("Project %s not found", request.Id.String()),
			}, nil
		}

		return PatchProjectsId500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return PatchProjectsId200Response{}, nil
}

func (s *StrictServer) PostHeartbeats(ctx context.Context, request PostHeartbeatsRequestObject) (PostHeartbeatsResponseObject, error) {
	result, err := s.HeartbeatsSvc.CreateOne(ctx, &service.HeartbeatModel{
		ProjectId:      request.Body.ProjectId,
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
		Id: result.Id,
	}, nil
}

func (s *StrictServer) GetHeartbeats(ctx context.Context, _ GetHeartbeatsRequestObject) (GetHeartbeatsResponseObject, error) {
	result, err := s.HeartbeatsSvc.FindMany(ctx)
	if err != nil {
		return GetHeartbeats500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	items := make([]Heartbeat, 0, len(result))
	for _, item := range result {
		items = append(items, Heartbeat{
			Id:             item.Id,
			ProjectId:      item.ProjectId,
			Title:          item.Title,
			IsPaused:       item.IsPaused,
			ScheduleFormat: ScheduleKind(item.ScheduleFormat),
			ScheduleValue:  item.ScheduleValue,
		})
	}

	return GetHeartbeats200JSONResponse(items), nil
}

func (s *StrictServer) GetHeartbeatsId(ctx context.Context, request GetHeartbeatsIdRequestObject) (GetHeartbeatsIdResponseObject, error) {
	result, err := s.HeartbeatsSvc.FindOne(ctx, request.Id)
	if err != nil {
		if errors.Is(err, service.ErrHeartbeatNotFound) {
			return GetHeartbeatsId404JSONResponse{
				Message: fmt.Sprintf("Heartbeat %s not found", request.Id.String()),
			}, nil
		}

		return GetHeartbeatsId500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return GetHeartbeatsId200JSONResponse{
		Id:             result.Id,
		ProjectId:      result.ProjectId,
		Title:          result.Title,
		IsPaused:       result.IsPaused,
		ScheduleFormat: ScheduleKind(result.ScheduleFormat),
		ScheduleValue:  result.ScheduleValue,
	}, nil
}

func (s *StrictServer) DeleteHeartbeatsId(ctx context.Context, request DeleteHeartbeatsIdRequestObject) (DeleteHeartbeatsIdResponseObject, error) {
	if err := s.HeartbeatsSvc.DeleteOne(ctx, request.Id); err != nil {
		if errors.Is(err, service.ErrHeartbeatNotFound) {
			return DeleteHeartbeatsId404JSONResponse{
				Message: fmt.Sprintf("Heartbeat %s not found", request.Id.String()),
			}, nil
		}

		return DeleteHeartbeatsId500JSONResponse{
			Message: fmt.Sprintf("Unexpected error: %s", err),
		}, nil
	}

	return DeleteHeartbeatsId200Response{}, nil
}
