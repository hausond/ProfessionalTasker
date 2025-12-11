package main

import (
	"ProfessionalTasker/internal/config"
	"ProfessionalTasker/internal/database"
	"ProfessionalTasker/internal/domain/task"
	"ProfessionalTasker/internal/entity"
	"ProfessionalTasker/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.MustLoad()                             // call function which load config
	pool, err := database.NewPostgresqlDB(&cfg.Database) // create connection to db and fill pool with object Database
	if err != nil {
		return
	}
	pool.AutoMigrate(&entity.Task{})                  // fill pool with task data
	router := gin.Default()                           // initialising of router
	repository := task.NewPgTaskRepo(pool)            // initialising of repository
	service := task.NewTasksService(repository)       // initialising of service
	handler.InitTaskRoute(router.Group("/"), service) // call function which create handlers, look more in description of `InitTaskRoute`
	router.Run(":8080")                               // run server
}
