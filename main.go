package main

import (
	"context"
	"github.com/berduk-dev/TODO/internal/handler"
	"github.com/berduk-dev/TODO/internal/repo"
	"github.com/berduk-dev/TODO/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"log"
)

func main() {
	connString := "postgres://todo:todo@localhost:5432/todo"
	conn, err := pgx.Connect(context.Background(), connString)
	if err != nil {
		log.Fatal("Ошибка при подключении к БД: ", err)
	}

	r := gin.Default()

	todoRepository := repo.New(conn)
	todoService := service.New(todoRepository)
	todoHandler := handler.New(todoService)

	r.POST("/users", todoHandler.CreateUser)                // Создание юзера
	r.POST("/users/:id/pages", todoHandler.CreatePage)      // Создание страницы по userID
	r.POST("/pages/:id/tasks", todoHandler.CreateTask)      // Создание задачи по pageID
	r.GET("/users/:id", todoHandler.GetUserByID)            // Получение пользователя по ID
	r.GET("/users/:id/pages", todoHandler.GetPagesByUserID) // Страницы пользователя
	r.GET("/pages/:id", todoHandler.GetPageByID)            // Страница по ID
	r.GET("/pages/:id/tasks", todoHandler.GetTasksByPageID) // Задачи страницы

	r.Run(":8080")
}
