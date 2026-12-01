package main

import (
	"EngineWorker/src/controllers/eventqueue"
	"EngineWorker/src/controllers/room"
	"os"

	"EngineWorker/src/database"
	"EngineWorker/src/debug"
	"EngineWorker/src/engine"

	ece "github.com/D-Gine/ECE"

	"github.com/gin-gonic/gin"
)

// func load_components_for_test(reg *ece.Registry, eng *engine.Engine) {
// 	e := eng.Entities().GetOrCreate("test1")

// 	reg.RegisterComponentByName[engine.Component]("TestComponent")
// 	testComp := engine.Component{
// 		Id:      "test1",
// 		Name:    "Test Component 1",
// 		Type_id: "TestComponent",
// 		Value:   67,
// 	}
// 	reg.AddComponentByName(e, "TestComponent", testComp)
// }

func main() {
	port := ":" + os.Getenv("API_PORT")

	// Create a Gin router with default middleware (logger and recovery)
	router := gin.Default()
	registry := ece.NewRegistry()
	eng := engine.NewEngine(registry)

	// Database setup
	debug.Message("=== DATABASE ===")
	err := database.ConnectDatabase()
	if err != nil {
		debug.ErrorMessage("failed to connect to database:" + err.Error())
	}
	database.RetreiveRoomInformations()

	router.Use(func(c *gin.Context) {
		c.Set("engine", eng)
		c.Next()
	})
	debug.Message("")

	rooms := router.Group("/room")
	{
		rooms.POST("/retreive_data", room.RetreiveData)
	}

	events := router.Group("/events")
	{
		events.GET("/process", eventqueue.Process)
		events.GET("/queue", eventqueue.GetEventQueue)
		events.GET("/unsubscribe", eventqueue.Unsubscribe)

		events.POST("/enqueue", eventqueue.Enqueue)
		events.POST("/subscribe", eventqueue.Subscribe)

		events.PUT("/breakpoint", eventqueue.EnqueueBreakpoint)
	}

	// load_components_for_test(registry, eng)

	if err := router.Run(port); err != nil {
		debug.ErrorMessage("Failed to start server:" + err.Error())
		os.Exit(1)
	}
}
