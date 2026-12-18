package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func reportJSON(r Report) map[string]any {
	metrics := []map[string]any{}
	values := []float64{}
	labels := []string{}
	for _, m := range r.Metrics {
		metrics = append(metrics, map[string]any{"k": m.K, "v": m.V, "raw": m.Raw})
		values = append(values, m.Raw); labels = append(labels, m.K)
	}
	return map[string]any{
		"metrics": metrics,
		"rows": []map[string]string{{"k": "score", "v": fmt.Sprintf("%.1f", r.Score)}, {"k": "recommendation", "v": "@" + r.Recommendation}},
		"chips": r.Chips,
		"hero": map[string]any{"values": values, "labels": labels},
		"score": r.Score,
	}
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara1732","porta":17320}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, reportJSON(Analyze(DemoInput()))) })
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", http.StatusMethodNotAllowed); return }
		inp := DemoInput()
		if err := json.NewDecoder(r.Body).Decode(&inp); err != nil { http.Error(w, "invalid JSON", http.StatusBadRequest); return }
		writeJSON(w, reportJSON(Analyze(inp)))
	})
	return mux
}
func serve() error {
	fmt.Println("ARA 1732 Handball Playbook at http://127.0.0.1:17320")
	return http.ListenAndServe("127.0.0.1:17320", handler())
}
