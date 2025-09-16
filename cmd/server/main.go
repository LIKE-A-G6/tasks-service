package main

import (
	"log"

	"github.com/LIKE-A-G6/tasks-service/internal/database"
	"github.com/LIKE-A-G6/tasks-service/internal/task"
	"github.com/LIKE-A-G6/tasks-service/internal/transport/grpc"
)

func main() {
	// Инициализация БД
	database.InitDB()

	// Репозиторий и сервис задач
	repo := task.NewTaskRepository(database.DB)
	svc := task.NewTaskService(repo)

	// Клиент к Users-сервису
	userClient, conn, err := grpc.NewUserClient("localhost:50051")
	if err != nil {
		log.Fatalf("failed to connect to users: %v", err)
	}
	defer conn.Close()

	// Запуск gRPC Tasks-сервиса
	if err := grpc.RunGRPC(svc, userClient); err != nil {
		log.Fatalf("Tasks gRPC server error: %v", err)
	}
}
