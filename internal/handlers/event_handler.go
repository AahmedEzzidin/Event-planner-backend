package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type EventHandler struct {
	DB *sql.DB
}

func NewEventHandler(db *sql.DB) *EventHandler {
	return &EventHandler{DB: db}
}

// GetAllEvents returns all events
func (h *EventHandler) GetAllEvents(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`
		SELECT id, user_id, title, description, location, start_time, end_time, created_at, updated_at 
		FROM events 
		ORDER BY start_time DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var events []map[string]interface{}
	for rows.Next() {
		var event struct {
			ID          int
			UserID      int
			Title       string
			Description string
			Location    string
			StartTime   string
			EndTime     string
			CreatedAt   string
			UpdatedAt   string
		}
		if err := rows.Scan(&event.ID, &event.UserID, &event.Title, &event.Description, 
			&event.Location, &event.StartTime, &event.EndTime, &event.CreatedAt, &event.UpdatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		events = append(events, map[string]interface{}{
			"id":          event.ID,
			"user_id":     event.UserID,
			"title":       event.Title,
			"description": event.Description,
			"location":    event.Location,
			"start_time":  event.StartTime,
			"end_time":    event.EndTime,
			"created_at":  event.CreatedAt,
			"updated_at":  event.UpdatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

// GetEventByID returns a single event by ID
func (h *EventHandler) GetEventByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	var event struct {
		ID          int
		UserID      int
		Title       string
		Description string
		Location    string
		StartTime   string
		EndTime     string
		CreatedAt   string
		UpdatedAt   string
	}

	err = h.DB.QueryRow(`
		SELECT id, user_id, title, description, location, start_time, end_time, created_at, updated_at 
		FROM events WHERE id = ?
	`, id).Scan(&event.ID, &event.UserID, &event.Title, &event.Description,
		&event.Location, &event.StartTime, &event.EndTime, &event.CreatedAt, &event.UpdatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          event.ID,
		"user_id":     event.UserID,
		"title":       event.Title,
		"description": event.Description,
		"location":    event.Location,
		"start_time":  event.StartTime,
		"end_time":    event.EndTime,
		"created_at":  event.CreatedAt,
		"updated_at":  event.UpdatedAt,
	})
}

// CreateEvent creates a new event
func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var event struct {
		UserID      int    `json:"user_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Location    string `json:"location"`
		StartTime   string `json:"start_time"`
		EndTime     string `json:"end_time"`
	}

	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.DB.Exec(
		"INSERT INTO events (user_id, title, description, location, start_time, end_time) VALUES (?, ?, ?, ?, ?, ?)",
		event.UserID, event.Title, event.Description, event.Location, event.StartTime, event.EndTime,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":          id,
		"user_id":     event.UserID,
		"title":       event.Title,
		"description": event.Description,
		"location":    event.Location,
		"start_time":  event.StartTime,
		"end_time":    event.EndTime,
	})
}

// UpdateEvent updates an existing event
func (h *EventHandler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	var event struct {
		UserID      int    `json:"user_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Location    string `json:"location"`
		StartTime   string `json:"start_time"`
		EndTime     string `json:"end_time"`
	}

	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = h.DB.Exec(
		"UPDATE events SET user_id = ?, title = ?, description = ?, location = ?, start_time = ?, end_time = ? WHERE id = ?",
		event.UserID, event.Title, event.Description, event.Location, event.StartTime, event.EndTime, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Event updated successfully"})
}

// DeleteEvent deletes an event
func (h *EventHandler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	_, err = h.DB.Exec("DELETE FROM events WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Event deleted successfully"})
}

