package http

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	HTTPHandlers *HTTPHandlers
}

func NewHTTPServer(HTTPHandler *HTTPHandlers) *HTTPServer {

	return &HTTPServer{
		HTTPHandlers: HTTPHandler,
	}
}

func (s *HTTPServer) Run() error {
	router := mux.NewRouter()

	router.Path("/tasks").Methods("POST ").HandlerFunc(s.HTTPHandlers.HandleCreateTask)
	router.Path("/tasks/{title} ").Methods("GET").HandlerFunc(s.HTTPHandlers.HandleGetTask)
	router.Path("/tasks").Methods("GET").HandlerFunc(s.HTTPHandlers.HandleGetAllTasks)
	router.Path("/tasks").Methods("GET").Queries("completed", "false").HandlerFunc(s.HTTPHandlers.HandleGetAllUncompletedTasks)
	router.Path("/tasks/{title}").Methods("PATCH").HandlerFunc(s.HTTPHandlers.HandleCompleteTask)
	router.Path("/tasks/{title}").Methods("DELETE").HandlerFunc(s.HTTPHandlers.HandleDeleteTask)
  
	if err := http.ListenAndServe(":5903", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}

	return nil
}
