package app

import (
	"sync"
	"net/http"
	"encoding/json"
	"log"
)


type Todo struct {
	ID int `json:"id"`
	Text string `json:"text"`
}

type App struct {
	mu sync.Mutex
	todos []Todo
}

  func NewApp() *App {
      return &App{
          todos: []Todo{},
      }
  }



func (a *App) TodosHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	if r.Method == "GET" {
		a.mu.Lock()
		defer a.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(a.todos)
		if err != nil {
			log.Printf("encode error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		
	} else if r.Method == "POST" {
		a.mu.Lock()
		defer a.mu.Unlock()
		var todo Todo
		defer r.Body.Close()
		err := json.NewDecoder(r.Body).Decode(&todo)
		if err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		todo.ID = len(a.todos) + 1
		a.todos = append(a.todos, todo)
		w.WriteHeader(http.StatusCreated)
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
