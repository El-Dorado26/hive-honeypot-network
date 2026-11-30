package main

import (
	"context" //Carries information about a task, including when it should stop or time out.
	"encoding/json"
	"log"
	"net/http" //Provides the tools for building an HTTP server and handling web requests.
	"time"

	"hive-honeypot-network/internal/alerts"
	"hive-honeypot-network/internal/auth"
	"hive-honeypot-network/internal/database"
	"hive-honeypot-network/internal/detection"
	"hive-honeypot-network/internal/events"
	"hive-honeypot-network/internal/rules"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := HealthResponse{
		Status:  "ok",
		Service: "HIVE API",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode health response: %v", err)
	}
}

func databaseHealthHandler(dbPing func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		if err := dbPing(ctx); err != nil {
			log.Printf("Database health check failed: %v", err)
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(map[string]string{
			"status":   "ok",
			"database": "connected",
		}); err != nil {
			log.Printf("Failed to encode database health response: %v", err)
		}
	}
}

func main() { //the function where program execution begins.
	db, err := database.Open() //tells HIVE to open the database connection.
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux() //makes a router, which is like a receptionist who directs people to the correct department.
	//mux is a multiplexer that matches the URL of each incoming request against a list of registered patterns and calls the handler for the pattern that most closely matches the URL.

	//Existing health endpoints. These endpoints are used to confirm if the API and database are running properly. They are used by monitoring tools to check the health of the system.
	mux.HandleFunc("/health", healthHandler)                            //Tells the router(receptionist) if someone visits /health, direct their request to healthHandler.
	mux.HandleFunc("/health/db", databaseHealthHandler(db.PingContext)) //Can HIVE communicate with PostgreSQL properly? If yes, return a 200 OK response. If not, return a 503 Service Unavailable response.

	// Event ingestion and retrieval endpoints
	store := database.NewDBStore(db)
	detectionEngine := detection.NewEngine(store)
	eventHandler := events.EventHandler{Store: store, Detector: detectionEngine}

	// Alert management endpoints
	alertHandler := alerts.Handler{Store: store}

	//User registration endpoint
	registrationHandler := auth.RegistrationHandler{Store: store}
	mux.HandleFunc("/api/v1/auth/register", registrationHandler.Register)

	// User login endpoint
	loginHandler := auth.LoginHandler{Store: store}
	mux.HandleFunc("/api/v1/auth/login", loginHandler.Login)

	mux.HandleFunc("/api/v1/events", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			auth.AuthMiddleware(http.HandlerFunc(eventHandler.List)).ServeHTTP(w, r)

		case http.MethodPost:
			eventHandler.Create(w, r)

		default:
			w.Header().Set("Allow", "GET, POST")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "Method not allowed",
			})
		}
	})

	addr := ":8080"
	// Alert management endpoints (ADMIN and ANALYST only)
	alertsAccess := auth.AuthMiddleware(
		auth.RequireRole("ADMIN", "ANALYST")(alertHandler),
	)

	mux.Handle("/api/v1/alerts", alertsAccess)
	mux.Handle("/api/v1/alerts/", alertsAccess)
	// Detection rule management endpoints
	ruleHandler := rules.Handler{Store: store, Audit: store}

	rulesReadAccess := auth.AuthMiddleware(
		auth.RequireRole("ADMIN", "ANALYST")(ruleHandler),
	)

	rulesWriteAccess := auth.AuthMiddleware(
		auth.RequireRole("ADMIN")(ruleHandler),
	)

	rulesAccess := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			rulesReadAccess.ServeHTTP(w, r)
			return
		}

		rulesWriteAccess.ServeHTTP(w, r)
	})

	mux.Handle("/api/v1/rules", rulesAccess)
	mux.Handle("/api/v1/rules/", rulesAccess)

	log.Printf("HIVE API starting on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}

}
