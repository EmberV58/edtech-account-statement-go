package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"example.com/edtech-statement/statement"
)

func main() {
	client, err := statement.NewClient()
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/statements", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		var input statement.AccountStatement
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		usage, err := client.UsageTimeseries(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		markdown := input.Markdown(time.Now().UTC(), string(usage))
		pdf, err := client.GeneratePDF(ctx, markdown)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, "%s", pdf)
	})
	log.Println("statement export listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
