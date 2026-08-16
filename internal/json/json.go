package json

import (
	"encoding/json"
	"net/http"
)

func Write(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Context-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
