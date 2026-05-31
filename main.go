package main

import (
	"p2-gc01-komacato/config"
	"p2-gc01-komacato/routes"

	"github.com/labstack/echo/v4"
)

func main() {
	// connect to database mySQL
	config.ConnectDB()

	// create new echo instance
	e := echo.New()

	// init routes
	routes.InitRoutes(e)

	// start server on port 8080
	e.Logger.Fatal(e.Start(":8080"))
}
