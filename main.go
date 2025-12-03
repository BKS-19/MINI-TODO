// main.go

package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Регистрация обработчиков маршрутов
	http.HandleFunc("/", viewHandler)            // Просмотр всех задач (HTML)
	http.HandleFunc("/todo-add", addFormHandler) // Добавление задачи через форму (POST)
	http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getTodosHandler(w, r)
		case http.MethodPost:
			addTodosHandler(w, r)
		case http.MethodDelete:
			deleteTodosHandler(w, r)
		default:
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	fmt.Printf("Сервер TODO запущен на http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", nil))

}
