package lottery

import (
	"encoding/json"
	"net/http"
)

func Get(w http.ResponseWriter, r *http.Request) {
	var (
		response []string
	)
	w.Header().Set("Content-Type", "application/json")

	ticket := r.URL.Query().Get("ticket")

	lotterys := Lottery.SearchAndClaim(ticket, 20)
	for _, lottery := range lotterys {
		response = append(response, string(lottery))
	}

	json.NewEncoder(w).Encode(response)
}
