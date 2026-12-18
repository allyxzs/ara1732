package main

import (
	"encoding/json"
	"fmt"
)

// Handball Playbook core: deterministic heuristics, standard library only.
func clamp(v, lo, hi float64) float64 {
	if v < lo { return lo }
	if v > hi { return hi }
	return v
}
func absf(v float64) float64 { if v < 0 { return -v }; return v }
func maxf(a, b float64) float64 { if a > b { return a }; return b }
func minf(a, b float64) float64 { if a < b { return a }; return b }

type Input struct {
	Defense float64 `json:"defense"`
	Pace float64 `json:"pace"`
	Shots float64 `json:"shots"`
	Goals float64 `json:"goals"`
	Turnovers float64 `json:"turnovers"`
	FastBreaks float64 `json:"fast_breaks"`
}
type Metric struct { K, V string; Raw float64 }
type Report struct {
	Metrics []Metric
	Score float64
	Recommendation string
	Chips []string
}

func Analyze(inp Input) Report {
	defense := clamp(inp.Defense, 1.0, 3.0)
	pace := clamp(inp.Pace, 0.0, 10.0)
	shots := clamp(inp.Shots, 10.0, 60.0)
	goals := clamp(inp.Goals, 0.0, 40.0)
	turnovers := clamp(inp.Turnovers, 0.0, 25.0)
	fast_breaks := clamp(inp.FastBreaks, 0.0, 20.0)
	efficiency := clamp(goals/maxf(shots,1.0)*100.0,0.0,100.0)
	defence_score := clamp(55.0+(defense-1.0)*8.0-turnovers*1.2+pace*1.5,0.0,100.0)
	transition := clamp(fast_breaks*6.0+pace*4.0-turnovers*1.5,0.0,100.0)
	security := clamp(100.0-turnovers*4.0,0.0,100.0)
	score := clamp(efficiency*0.30+defence_score*0.25+transition*0.25+security*0.20,0.0,100.0)
	rec := "rec_low"
	if turnovers >= 15.0 { rec = "rec_warn" } else if score >= 72 { rec = "rec_high" } else if score >= 50 { rec = "rec_mid" }
	return Report{Metrics: []Metric{{K: "efficiency", V: fmt.Sprintf("%.0f%%", efficiency), Raw: efficiency}, {K: "defence_score", V: fmt.Sprintf("%.0f", defence_score), Raw: defence_score}, {K: "transition", V: fmt.Sprintf("%.0f", transition), Raw: transition}, {K: "security", V: fmt.Sprintf("%.0f", security), Raw: security}}, Score: score, Recommendation: rec, Chips: []string{"cross", "pivot_screen", "wing", "second_wave", "seven"}}
}
func DemoInput() Input { return Input{Defense: 2.0, Pace: 6.0, Shots: 42.0, Goals: 26.0, Turnovers: 9.0, FastBreaks: 7.0} }

var recTexts map[string]map[string]string
var metricLabels map[string]map[string]string
var titleTexts map[string]string
func init() {
	_ = json.Unmarshal([]byte("{\"en\": {\"rec_high\": \"Push the fast break \u2014 efficiency and transition agree\", \"rec_mid\": \"Solid base \u2014 feed the pivot to bend the wall\", \"rec_low\": \"Slow it down, protect the ball, rebuild the attack\", \"rec_warn\": \"Turnovers are feeding their break \u2014 value every pass\"}, \"pt\": {\"rec_high\": \"Acelere o contra-ataque \u2014 efici\u00eancia e transi\u00e7\u00e3o concordam\", \"rec_mid\": \"Base s\u00f3lida \u2014 alimente o piv\u00f4 para entortar a muralha\", \"rec_low\": \"Desacelere, proteja a bola e reconstrua o ataque\", \"rec_warn\": \"Os erros est\u00e3o alimentando o contra-ataque deles \u2014 valorize cada passe\"}, \"es\": {\"rec_high\": \"Empuja el contraataque \u2014 eficiencia y transici\u00f3n coinciden\", \"rec_mid\": \"Base s\u00f3lida \u2014 alimenta al p\u00edvot para doblar el muro\", \"rec_low\": \"Frena, protege el bal\u00f3n y reconstruye el ataque\", \"rec_warn\": \"Las p\u00e9rdidas alimentan su contraataque \u2014 valora cada pase\"}}"), &recTexts)
	_ = json.Unmarshal([]byte("{\"en\": {\"efficiency\": \"Shooting efficiency\", \"defence_score\": \"Defensive solidity\", \"transition\": \"Transition threat\", \"security\": \"Ball security\"}, \"pt\": {\"efficiency\": \"Efici\u00eancia de arremesso\", \"defence_score\": \"Solidez defensiva\", \"transition\": \"Amea\u00e7a de transi\u00e7\u00e3o\", \"security\": \"Seguran\u00e7a da bola\"}, \"es\": {\"efficiency\": \"Eficiencia de lanzamiento\", \"defence_score\": \"Solidez defensiva\", \"transition\": \"Amenaza de transici\u00f3n\", \"security\": \"Seguridad del bal\u00f3n\"}}"), &metricLabels)
	_ = json.Unmarshal([]byte("{\"en\": \"Handball Playbook\", \"pt\": \"Playbook de Handebol\", \"es\": \"Playbook de Balonmano\"}"), &titleTexts)
}
func RecText(lang, key string) string { if m, ok := recTexts[lang]; ok { return m[key] }; return recTexts["en"][key] }
func MetricLabel(lang, key string) string { if m, ok := metricLabels[lang]; ok { return m[key] }; return metricLabels["en"][key] }
func TitleText(lang string) string { if t, ok := titleTexts[lang]; ok { return t }; return titleTexts["en"] }
func PrintReport(r Report, lang string) {
	fmt.Println(TitleText(lang))
	for _, m := range r.Metrics { fmt.Printf("%s: %s\n", MetricLabel(lang, m.K), m.V) }
	scoreWord := "Score"; if lang != "en" { scoreWord = "Índice" }
	recWord := "Recommendation"; if lang == "pt" { recWord = "Recomendação" }; if lang == "es" { recWord = "Recomendación" }
	fmt.Printf("%s: %.1f/100\n", scoreWord, r.Score)
	fmt.Printf("%s: %s\n", recWord, RecText(lang, r.Recommendation))
}
