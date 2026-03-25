package main

import (
	"CLI-Task_Tracker_REST_API/http"
	"CLI-Task_Tracker_REST_API/todo"
	"fmt"
)

func main() {
	todoList := todo.NewList()
	httpHandlers := http.NewHTTPHandlers(todoList)
	httpServer := http.NewHTTPServer(httpHandlers)

	if err := httpServer.Run(); err != nil {
		fmt.Println("failed to start http server:", err)
	}

}
