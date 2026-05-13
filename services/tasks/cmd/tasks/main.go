package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"example.com/pz13-rabbit/services/tasks/internal/amqpclient"
	"example.com/pz13-rabbit/services/tasks/internal/httpapi"
)

func main() {
	rabbitURL := os.Getenv("RABBIT_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}

	queueName := os.Getenv("QUEUE_NAME")
	if queueName == "" {
		queueName = "task_events"
	}

	serverAddr := os.Getenv("SERVER_ADDR")
	if serverAddr == "" {
		serverAddr = ":8082"
	}

	conn := amqpclient.MustConnect(rabbitURL)
	defer conn.Close()

	ch := amqpclient.MustChannel(conn)
	defer ch.Close()

	_, err := amqpclient.DeclareQueue(ch, queueName)
	if err != nil {
		log.Fatalf("queue declare error: %v", err)
	}

	handler := httpapi.NewHandler(ch, queueName)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/tasks", handler.CreateTask)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	srv := &http.Server{
		Addr:         serverAddr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("tasks service started on http://%s", serverAddr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("http server error: %v", err)
	}
}
