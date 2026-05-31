package routes

import (
	"p2-gc01-komacato/handlers"

	"github.com/labstack/echo/v4"
)

// function init routes
func InitRoutes(e *echo.Echo) {
	// route for employee
	e.POST("/employees", handlers.CreateEmployee)
	e.GET("/employees", handlers.GetAllEmployees)
	e.GET("/employees/:id", handlers.GetEmployeeByID)
	e.PUT("/employees/:id", handlers.UpdateEmployee)
	e.DELETE("/employees/:id", handlers.DeleteEmployee)
}