package grpc

import (
	"context"

	taskpb "github.com/LIKE-A-G6/project-protos/proto/task"
	userpb "github.com/LIKE-A-G6/project-protos/proto/user"
	"github.com/LIKE-A-G6/tasks-service/internal/task"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type Handler struct {
	svc        *task.TaskService
	userClient userpb.UserServiceClient
	taskpb.UnimplementedTaskServiceServer
}

func NewHandler(svc *task.TaskService, uc userpb.UserServiceClient) *Handler {
	return &Handler{svc: svc, userClient: uc}
}

func (h *Handler) CreateTask(ctx context.Context, req *taskpb.CreateTaskRequest) (*taskpb.CreateTaskResponse, error) {
	// Проверка существования пользователя
	if _, err := h.userClient.GetUser(ctx, &userpb.User{Id: req.UserId}); err != nil {
		return nil, status.Errorf(codes.NotFound, "user %d not found: %v", req.UserId, err)
	}
	// Создание задачи
	t, err := h.svc.CreateTask(task.Task{UserID: uint(req.UserId), Task: req.Task})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create task: %v", err)
	}
	return &taskpb.CreateTaskResponse{
		Task: &taskpb.Task{Id: uint32(t.ID), UserId: uint32(t.UserID), Task: t.Task, IsDone: t.IsDone},
	}, nil
}

func (h *Handler) GetTask(ctx context.Context, req *taskpb.GetTaskRequest) (*taskpb.Task, error) {
	// Получение задачи
	t, err := h.svc.GetTaskByID(uint(req.Id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Errorf(codes.NotFound, "task with ID %d not found", req.Id)
		}
		return nil, status.Errorf(codes.Internal, "failed to get task: %v", err)
	}
	return &taskpb.Task{
		Id:     uint32(t.ID),
		UserId: uint32(t.UserID),
		Task:   t.Task,
		IsDone: t.IsDone,
	}, nil
}

func (h *Handler) ListTasks(ctx context.Context, req *taskpb.ListTasksRequest) (*taskpb.ListTasksResponse, error) {
	tasks, err := h.svc.ListTasks()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list tasks: %v", err)
	}
	var pbTasks []*taskpb.Task
	for _, t := range tasks {
		pbTasks = append(pbTasks, &taskpb.Task{
			Id:     uint32(t.ID),
			UserId: uint32(t.UserID),
			Task:   t.Task,
			IsDone: t.IsDone,
		})
	}
	return &taskpb.ListTasksResponse{
		Tasks: pbTasks,
	}, nil
}

func (h *Handler) ListTasksByUser(ctx context.Context, req *taskpb.ListTasksByUserRequest) (*taskpb.ListTasksByUserResponse, error) {
	// Проверка существования пользователя
	if _, err := h.userClient.GetUser(ctx, &userpb.User{Id: req.UserId}); err != nil {
		return nil, status.Errorf(codes.NotFound, "user %d not found: %v", req.UserId, err)
	}
	// Получение задач пользователя
	tasks, err := h.svc.ListTasksByUser(uint(req.UserId))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list tasks by user: %v", err)
	}
	var pbTasks []*taskpb.Task
	for _, t := range tasks {
		pbTasks = append(pbTasks, &taskpb.Task{
			Id:     uint32(t.ID),
			UserId: uint32(t.UserID),
			Task:   t.Task,
			IsDone: t.IsDone,
		})
	}
	return &taskpb.ListTasksByUserResponse{
		Tasks: pbTasks,
	}, nil
}

func (h *Handler) UpdateTask(ctx context.Context, req *taskpb.UpdateTaskRequest) (*taskpb.UpdateTaskResponse, error) {
	// Получение существующей задачи
	tExisting, err := h.svc.GetTaskByID(uint(req.Id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Errorf(codes.NotFound, "task with ID %d not found", req.Id)
		}
		return nil, status.Errorf(codes.Internal, "failed to get task: %v", err)
	}
	// Проверка существования пользователя
	if _, err := h.userClient.GetUser(ctx, &userpb.User{Id: uint32(tExisting.UserID)}); err != nil {
		return nil, status.Errorf(codes.NotFound, "user %d not found: %v", tExisting.UserID, err)
	}
	// Обновление задачи
	t := task.Task{
		Task:   req.Task,
		IsDone: req.IsDone,
	}
	updated, err := h.svc.UpdateTask(uint(req.Id), t)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update task: %v", err)
	}
	return &taskpb.UpdateTaskResponse{
		Task: &taskpb.Task{
			Id:     uint32(updated.ID),
			UserId: uint32(updated.UserID),
			Task:   updated.Task,
			IsDone: updated.IsDone,
		},
	}, nil
}

func (h *Handler) DeleteTask(ctx context.Context, req *taskpb.DeleteTaskRequest) (*taskpb.DeleteTaskResponse, error) {
	// Получение задачи для проверки user_id
	t, err := h.svc.GetTaskByID(uint(req.Id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return &taskpb.DeleteTaskResponse{Success: true}, nil
		}
		return nil, status.Errorf(codes.Internal, "failed to get task: %v", err)
	}
	// Проверка существования пользователя
	if _, err := h.userClient.GetUser(ctx, &userpb.User{Id: uint32(t.UserID)}); err != nil {
		return nil, status.Errorf(codes.NotFound, "user %d not found: %v", t.UserID, err)
	}
	// Удаление задачи
	success, err := h.svc.DeleteTask(uint(req.Id))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete task: %v", err)
	}
	return &taskpb.DeleteTaskResponse{Success: success}, nil
}
