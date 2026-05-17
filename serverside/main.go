package main

import (
	"fmt"
	"log"
	"net/http"

	"logicquiz/serverside/config"
	"logicquiz/serverside/handlers"
	"logicquiz/serverside/repository"
	"logicquiz/serverside/storage"
)

func main() {
	cfg := config.Load()

	db, err := repository.OpenPostgres(cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer db.Close()

	fileTaskStore := storage.NewTaskStore()
	if err := fileTaskStore.LoadFromFile(cfg.TasksFile); err != nil {
		log.Fatalf("failed to load tasks from %s: %v", cfg.TasksFile, err)
	}

	taskRepo := repository.NewTaskRepository(db)
	if err := taskRepo.SeedTasks(fileTaskStore.GetAll()); err != nil {
		log.Fatalf("failed to seed tasks: %v", err)
	}

	statsRepo := repository.NewStatsRepository(db)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	profileRepo := repository.NewProfileRepository(db)

	tasksHandler := &handlers.TasksHandler{
	TaskReader:  taskRepo,
	SessionRepo: sessionRepo,
	}

	statsHandler := &handlers.StatsHandler{
		StatsWriter: statsRepo,
		SessionRepo: sessionRepo,
	}

	authHandler := &handlers.AuthHandler{
		UserRepo:    userRepo,
		SessionRepo: sessionRepo,
	}

	profileHandler := &handlers.ProfileHandler{
		SessionRepo: sessionRepo,
		ProfileRepo: profileRepo,
	}

	adminRepo := repository.NewAdminRepository(db)

	adminHandler := &handlers.AdminHandler{
		AdminRepo: adminRepo,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/tasks", tasksHandler.GetTasks)
	mux.HandleFunc("/api/stats", statsHandler.PostStats)
	mux.HandleFunc("/api/stats/summary", statsHandler.GetSummary)

	mux.HandleFunc("/api/register", authHandler.Register)
	mux.HandleFunc("/api/login", authHandler.Login)
	mux.HandleFunc("/api/logout", authHandler.Logout)
	mux.HandleFunc("/api/me", profileHandler.GetMe)

	mux.HandleFunc("/admin", adminHandler.Dashboard)
	mux.HandleFunc("/admin/tasks/add", adminHandler.AddTask)
	mux.HandleFunc("/admin/tasks/delete", adminHandler.DeleteTask)
	mux.HandleFunc("/admin/users/delete", adminHandler.DeleteUser)
	mux.HandleFunc("/admin/users/reset-password", adminHandler.ResetPassword)

	addr := ":" + cfg.Port
	fmt.Println("Backend server running at http://localhost" + addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}