package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"example.com/pz13-rabbit/services/tasks/internal/publisher"
	amqp "github.com/rabbitmq/amqp091-go"
)

type TaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TaskResponse struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
}

type Handler struct {
	channel   *amqp.Channel
	queueName string
}

func NewHandler(ch *amqp.Channel, queueName string) *Handler {
	return &Handler{channel: ch, queueName: queueName}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req TaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	taskID := publisher.NewTaskID()

	eventErr := publisher.PublishTaskCreated(r.Context(), h.channel, h.queueName, taskID)
	if eventErr != nil {
		log.Printf("publish error: %v", eventErr)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(TaskResponse{TaskID: taskID, Status: "created"})
}
