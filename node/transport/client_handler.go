package transport

import (
	"encoding/json"
	"net/http"
	"ticket-payment-cluster/node/core"
)

type HoldSeatRequest struct {
	SeatID   string `json:"seat_id"`
	UserID   string `json:"user_id"`
	ClientID string `json:"client_id"`
}

type PayConfirmRequest struct {
	HoldID         string  `json:"hold_id"`
	UserID         string  `json:"user_id"`
	Amount         float64 `json:"amount"`
	IdempotencyKey string  `json:"idempotency_key"`
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func RegisterClientRoutes(mux *http.ServeMux, node *core.Node) {
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{
			"status":  "OK",
			"node_id": node.Config.NodeID,
			"role":    node.CurrentRole,
			"term":    node.CurrentTerm,
		})
	})

	mux.HandleFunc("/book/hold", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
			return
		}
		var req HoldSeatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}
		WriteJSON(w, http.StatusAccepted, map[string]any{
			"accepted": true,
			"node_id":  node.Config.NodeID,
			"seat_id":  req.SeatID,
		})
	})

	mux.HandleFunc("/payment/confirm", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
			return
		}
		var req PayConfirmRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}
		WriteJSON(w, http.StatusAccepted, map[string]any{
			"accepted":        true,
			"node_id":         node.Config.NodeID,
			"idempotency_key": req.IdempotencyKey,
		})
	})
}