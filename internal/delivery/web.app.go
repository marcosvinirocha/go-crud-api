package delivery

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/marcosvinirocha/gocrudapi/internal/delivery/dependencies"
	"github.com/marcosvinirocha/gocrudapi/internal/interfaces/handlers"
)

func Start() {
	container := dependencies.Setup()

	router := gin.Default()

	err := container.Invoke(func(taskHandler *handlers.TaskHadler) {
		router.POST("/tasks", taskHandler.CreateTask)
		router.GET("/tasks", taskHandler.GetAllTasks)
		router.PUT("/tasks/:id", taskHandler.UpdateTask)
		router.DELETE("/tasks/:id", taskHandler.DeleteTask)

		log.Println("Starting server on :8080")

		router.Run(":8080")
	})

	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
