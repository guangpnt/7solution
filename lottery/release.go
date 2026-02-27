package lottery

import (
	"encoding/json"
	"net/http"
)

func Release(w http.ResponseWriter, r *http.Request) {
	var (
		response struct {
			Current uint32 `json:"current"`
		}
	)
	w.Header().Set("Content-Type", "application/json")

	response.Current = Lottery.Release()

	json.NewEncoder(w).Encode(response)
}
