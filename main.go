package main

import (
	"github.com/gin-gonic/gin"
	"github.com/snghnaveen/task-api/task"
)

func main() {
	store := task.NewTaskStore()
	handler := task.NewHandler(store)

	r := gin.Default()

	r.POST("/tasks", handler.CreateTask)
	r.GET("/tasks", handler.ListTasks)
	r.GET("/tasks/:id", handler.GetTask)
	r.PUT("/tasks/:id", handler.UpdateTask)
	r.DELETE("/tasks/:id", handler.DeleteTask)

	r.Run(":8080")
}
