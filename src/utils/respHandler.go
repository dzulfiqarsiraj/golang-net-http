package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

func RespHelper(w http.ResponseWriter, statusCode int, res Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("ERROR[%d]: Failed to encode response: %v", statusCode, err)
	}

	if statusCode > 300 {
		log.Printf("ERROR[%d]: %v", statusCode, res.Message)
	}

}
