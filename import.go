package main

import (
	"io"
	"net/http"
	"strconv"
	"strings"
)

// handleImport loads many items at once from a CSV body: one "name,quantity" per line.
func handleImport(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		imported := 0
		for _, line := range strings.Split(string(body), "\n") {
			fields := strings.Split(line, ",")
			if len(fields) < 2 {
				continue
			}
			qty, _ := strconv.Atoi(fields[1])
			store.items[fields[0]] = Item{Name: fields[0], Quantity: qty}
			imported++
		}
		writeJSON(w, http.StatusOK, map[string]int{"imported": imported})
	}
}
