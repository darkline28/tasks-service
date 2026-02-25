package grpc

import (
	"context"
	"errors"
	"fmt"

	taskpb "github.com/darkline28/project-protos/proto/task"
	userpb "github.com/darkline28/project-protos/proto/user"
	"github.com/darkline28/tasks-service/internal/task"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	svc        task.Service
	userClient userpb.UserServiceClient
	taskpb.UnimplementedTaskServiceServer
}

func NewHandler(svc task.Service, uc userpb.UserServiceClient) *Handler {
	return &Handler{svc: svc, userClient: uc}
}

func (h *Handler) CreateTask(ctx context.Context, req *taskpb.CreateTaskRequest) (*taskpb.CreateTaskResponse, error) {
	// 1. Проверить пользователя:
	if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %d not found: %w", req.UserId, err)
	}
	// 2. Внутренняя логика:
	t, err := h.svc.Create(task.Task{UserID: int(req.UserId), Title: req.Title})
	if err != nil {
		return nil, err
	}
	// 3. Ответ:
	return &taskpb.CreateTaskResponse{Task: &taskpb.Task{Id: uint32(t.ID), UserId: uint32(t.UserID), Title: t.Title, IsDone: t.IsDone}}, nil
}

func (h *Handler) GetTask(ctx context.Context, req *taskpb.GetTaskRequest) (*taskpb.GetTaskResponse, error) {
	t, err := h.svc.GetByID(int(req.Id))
	if err != nil {
		return nil, err
	}
	return &taskpb.GetTaskResponse{Task: &taskpb.Task{Id: uint32(t.ID), UserId: uint32(t.UserID), Title: t.Title, IsDone: t.IsDone}}, nil
}

func (h *Handler) ListTasks(ctx context.Context, req *taskpb.ListTasksRequest) (*taskpb.ListTasksResponse, error) {
	allTasks, err := h.svc.List()
	if err != nil {
		return nil, err
	}
	// var tasks []*taskpb.Task

	// for _, tsk := range allTasks{
	// 	task := taskpb.Task{
	// 		Id: uint32(tsk.ID),
	// 		Title: tsk.Title,
	// 		UserId: uint32(tsk.UserID),
	// 		IsDone: tsk.IsDone,
	// 	}
	// 	tasks = append(tasks, &task)
	// }
	// return &taskpb.ListTasksResponse{Tasks: tasks}, nil

	resp := &taskpb.ListTasksResponse{}
	for _, tsk := range allTasks {
		resp.Tasks = append(resp.Tasks, &taskpb.Task{
			Id:     uint32(tsk.ID),
			Title:  tsk.Title,
			UserId: uint32(tsk.UserID),
			IsDone: tsk.IsDone,
		})
	}
	return resp, nil
}

func (h *Handler) ListTasksByUser(ctx context.Context, req *taskpb.ListTasksByUserRequest) (*taskpb.ListTasksByUserResponse, error) {
	usersTasks, err := h.svc.FindByUserID(int(req.UserId))
	if err != nil {
		return nil, err
	}

	resp := &taskpb.ListTasksByUserResponse{}

	for _, tsk := range usersTasks {
		resp.Tasks = append(resp.Tasks, &taskpb.Task{
			Id:     uint32(tsk.ID),
			Title:  tsk.Title,
			UserId: uint32(tsk.UserID),
			IsDone: tsk.IsDone,
		})
	}
	return resp, nil
}

func (h *Handler) UpdateTask(ctx context.Context, req *taskpb.UpdateTaskRequest) (*taskpb.UpdateTaskResponse, error) {

	updateTask, err := h.svc.Update(int(req.Id), req.Title, req.IsDone)
	if err != nil {
		return nil, err
	}
	return &taskpb.UpdateTaskResponse{Task: &taskpb.Task{Id: uint32(updateTask.ID), Title: updateTask.Title, UserId: uint32(updateTask.UserID), IsDone: updateTask.IsDone}}, nil
}

func (h *Handler) DeleteTask(ctx context.Context, req *taskpb.DeleteTaskRequest) (*taskpb.DeleteTaskResponse, error) {
	err := h.svc.Delete(int(req.Id))

	if errors.Is(err, task.ErrInvalidID) {
		return nil, status.Error(codes.InvalidArgument, "invalid id")
	}
	if errors.Is(err, task.ErrTaskNotFound) {
		return nil, status.Error(codes.NotFound, "task not found")
	}
	if err != nil {
		return nil, err
	}
	return &taskpb.DeleteTaskResponse{}, nil
}
