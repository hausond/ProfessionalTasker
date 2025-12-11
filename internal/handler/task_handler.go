package handler

import (
	"ProfessionalTasker/internal/domain/task"
	"ProfessionalTasker/internal/dto"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TaskRoute struct {
	service task.Service // struct for handlers
}

func InitTaskRoute(r *gin.RouterGroup, service task.Service) {
	taskRoute := &TaskRoute{service: service}
	group := r.Group("/tasks")
	{
		group.GET("/", taskRoute.GetAllRoute)
		group.POST("/create", taskRoute.CreateRoute)
		group.DELETE("/delete/:id", taskRoute.DeleteRoute) // function which initialising router, create handlers, up functions and unites in group (/tasks), this means, what any route in this group started of "/tasks/..."
		group.PUT("/update/:id", taskRoute.UpdateRoute)
		group.GET("/:id", taskRoute.GetRoute)
	}
}

func (sr *TaskRoute) CreateRoute(c *gin.Context) {
	var request dto.TaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := sr.service.CreateTask(c.Request.Context(), &request) // function which call a service create and catching errors
	if err != nil {
		c.AbortWithError(500, err)
		return
	}
	c.JSON(200, result)
}

func (sr *TaskRoute) UpdateRoute(c *gin.Context) {
	var request dto.TaskRequest
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.AbortWithError(404, err)
		return
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := sr.service.UpdateTask(c.Request.Context(), id, &request) // function which call a service update and catching errors
	if err != nil {
		c.AbortWithError(500, err)
		return
	}
	c.JSON(200, result)
}

func (sr *TaskRoute) GetRoute(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.AbortWithError(404, err)
		return
	}
	result, err := sr.service.GetTask(c.Request.Context(), id) // function which call a service get task by id and catching errors
	if err != nil {
		c.AbortWithError(500, err)
		return
	}
	c.JSON(200, result)
}

func (sr *TaskRoute) DeleteRoute(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.AbortWithError(500, err)
		return
	}
	err = sr.service.RemoveTask(c.Request.Context(), id) // function which call a service remove and catching errors
	if err != nil {
		c.AbortWithError(404, err)
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}

func (sr *TaskRoute) GetAllRoute(c *gin.Context) {
	result, err := sr.service.GetAllTasks(c.Request.Context()) // function which call a service get all tasks and catching errors
	if err != nil {
		c.AbortWithError(500, err)
		return
	}
	c.JSON(200, result)
}
