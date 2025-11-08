package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/irsalhamdi/restserver/model"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.HelloRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	resp := model.HelloReply{Message: "Halo, " + req.Name} // <-- ubah "Hello" -> "Halo"
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("encode error: %v", err)
		http.Error(w, `{"message":"internal error"}`, http.StatusInternalServerError)
	}
}
