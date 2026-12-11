package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/utkarshIsAProgrammer/cinego"
	"github.com/utkarshIsAProgrammer/cinego/internal/booking"
)

func main() {
	addr := env("REDIS_ADDR", "localhost:6379")
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("REDIS_PASSWORD"), PoolSize: 500, MinIdleConns: 50})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis unavailable: %v", err)
	}
	api := &api{service: booking.NewService(booking.NewRedisStore(rdb))}
	mux := http.NewServeMux()
	mux.Handle("/", cinego.FrontendHandler())
	mux.HandleFunc("GET /healthz", api.health)
	mux.HandleFunc("POST /v1/bookings", api.book)
	mux.HandleFunc("POST /v1/bookings/{id}/confirm", api.confirm)
	mux.HandleFunc("DELETE /v1/bookings/{id}", api.release)
	mux.HandleFunc("GET /v1/movies/{movieID}/bookings", api.list)
	server := &http.Server{Addr: env("HTTP_ADDR", ":8080"), Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("CineGo listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

type api struct{ service *booking.Service }

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (a *api) book(w http.ResponseWriter, r *http.Request) {
	var b booking.Booking
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(&b); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	result, err := a.service.Book(r.Context(), b)
	if err != nil {
		if errors.Is(err, booking.ErrSeatAlreadyBooked) {
			writeError(w, http.StatusConflict, err.Error())
		} else if errors.Is(err, booking.ErrInvalidBooking) {
			writeError(w, http.StatusBadRequest, err.Error())
		} else {
			writeError(w, http.StatusServiceUnavailable, "booking service unavailable")
		}
		return
	}
	writeJSON(w, http.StatusCreated, result)
}
func (a *api) confirm(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID string `json:"user_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil || input.UserID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	b, err := a.service.Confirm(r.Context(), r.PathValue("id"), input.UserID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}
func (a *api) release(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	if err := a.service.Release(r.Context(), r.PathValue("id"), userID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (a *api) list(w http.ResponseWriter, r *http.Request) {
	movieID := strings.TrimSpace(r.PathValue("movieID"))
	if movieID == "" {
		writeError(w, http.StatusBadRequest, "movieID is required")
		return
	}
	items, err := a.service.ListBookings(r.Context(), movieID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list bookings")
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func writeStoreError(w http.ResponseWriter, err error) {
	status := http.StatusNotFound
	if errors.Is(err, booking.ErrNotOwner) {
		status = http.StatusForbidden
	} else if errors.Is(err, booking.ErrAlreadyConfirmed) {
		status = http.StatusConflict
	} else if !errors.Is(err, booking.ErrSessionNotFound) {
		status = http.StatusInternalServerError
	}
	writeError(w, status, err.Error())
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
