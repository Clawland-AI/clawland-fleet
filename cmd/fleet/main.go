// Package main is the entry point for the Clawland Fleet Manager.
// Fleet Manager handles Cloud-Edge orchestration: node registration,
// heartbeat monitoring, event collection, and command dispatch.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Clawland-AI/clawland-fleet/pkg/fleet"
)

const version = "0.1.0"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	registry := fleet.NewRegistry()

	mux := http.NewServeMux()

	// CORS middleware for dashboard UI integration
	mux.HandleFunc("/api/v1/nodes", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			return
		}

		switch r.Method {
		case http.MethodGet:
			nodes := registry.List()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(nodes)
		case http.MethodPost:
			var node fleet.Node
			if err := json.NewDecoder(r.Body).Decode(&node); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			registry.Register(&node)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(node)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			NodeID string `json:"node_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.NodeID == "" {
			http.Error(w, "Invalid heartbeat request", http.StatusBadRequest)
			return
		}

		if ok := registry.Heartbeat(req.NodeID); !ok {
			http.Error(w, "Node not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "acknowledged"})
	})

	mux.HandleFunc("/api/v1/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			return
		}

		switch r.Method {
		case http.MethodGet:
			events := registry.ListEvents()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(events)
		case http.MethodPost:
			var ev fleet.Event
			if err := json.NewDecoder(r.Body).Decode(&ev); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			registry.AddEvent(ev)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(ev)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/nodes/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			return
		}

		if r.Method == http.MethodPost && len(r.URL.Path) > len("/api/v1/nodes/") {
			parts := r.URL.Path[len("/api/v1/nodes/"):]
			// expecting {node_id}/command
			if len(parts) > 8 && parts[len(parts)-8:] == "/command" {
				nodeID := parts[:len(parts)-8]
				var cmdReq struct {
					Command string `json:"command"`
				}
				if err := json.NewDecoder(r.Body).Decode(&cmdReq); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				cmd := &fleet.Command{
					ID:        fmt.Sprintf("cmd-%d", time.Now().UnixNano()),
					NodeID:    nodeID,
					Command:   cmdReq.Command,
					Status:    "acknowledged",
					Timestamp: time.Now(),
				}
				registry.AddCommand(cmd)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusAccepted)
				json.NewEncoder(w).Encode(cmd)
				return
			}
		}
		http.Error(w, "Not found", http.StatusNotFound)
	})

	fmt.Printf("🦉 Clawland Fleet Manager v%s\n", version)
	fmt.Printf("   Cloud-Edge orchestration starting on :%s...\n", port)
	fmt.Println("   Waiting for edge agent registrations...")

	log.Printf("Fleet Manager listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
