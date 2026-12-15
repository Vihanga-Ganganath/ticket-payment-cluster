package transport

import (
	"encoding/json"
	"net/http"
	"ticket-payment-cluster/node/core"
)

/* HoldSeatRequest defines the strongly-typed Go structure used to deserialize incoming JSON
   payloads on POST /book/hold. Fields must start with uppercase letters (exported) so Go's
   encoding/json package can populate them, while the `json:"..."` tags map snake_case keys
   from the browser request to each Go field. */

type HoldSeatRequest struct {
	SeatID   string `json:"seat_id"`
	UserID   string `json:"user_id"`
	ClientID string `json:"client_id"`
}

/* PayConfirmRequest defines the Go structure used to deserialize incoming payment confirmation
   JSON payloads on POST /payment/confirm. It links the payment to an active seat reservation
   (HoldID) for a specific user (UserID), records the payment Amount as a float64, and carries
   an IdempotencyKey so repeated network retries do not process the same payment twice. */

type PayConfirmRequest struct {
	HoldID         string  `json:"hold_id"`
	UserID         string  `json:"user_id"`
	Amount         float64 `json:"amount"`
	IdempotencyKey string  `json:"idempotency_key"`
}

// WriteJSON serializes payload as JSON and writes it to the HTTP response with the given status code.
// Content-Type must be set before calling WriteHeader so the browser parses the response as JSON.

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)//_= tells to ignore the error not as compiler warning
}

/* RegisterClientRoutes registers the public-facing HTTP API endpoints used by the web dashboard
   and external clients onto the provided HTTP multiplexer (mux). Separating client routes from
   internal peer-to-peer cluster routes keeps transport concerns modular while giving each handler
   direct access to the node's state. */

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
		// Stream and deserialize the JSON request body into the req struct via pointer (&req);
		// reject malformed JSON payloads early with a 400 Bad Request response.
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