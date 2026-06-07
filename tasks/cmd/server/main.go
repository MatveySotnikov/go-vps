package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Чтение порта из переменной окружения
	port := os.Getenv("TASKS_PORT")
	if port == "" {
		port = "8082" // значение по умолчанию
	}

	// Вывод информации о конфигурации (можно увидеть в journalctl)
	log.Printf("Starting Tasks Service on port %s", port)
	log.Printf("AUTH_BASE_URL=%s", os.Getenv("AUTH_BASE_URL"))
	log.Printf("REDIS_ADDR=%s", os.Getenv("REDIS_ADDR"))
	log.Printf("LOG_LEVEL=%s", os.Getenv("LOG_LEVEL"))

	// Создаём маршрутизатор
	mux := http.NewServeMux()

	// Эндпоинт проверки здоровья
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Пример рабочего эндпоинта (можно заменить на свои)
	mux.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
		// Просто возвращаем тестовый список задач
		tasks := []map[string]interface{}{
			{"id": "1", "title": "Sample task", "done": false},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tasks)
	})

	// Запуск сервера
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
