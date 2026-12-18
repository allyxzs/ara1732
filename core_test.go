package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoScore(t *testing.T) { r := Analyze(DemoInput()); if r.Score < 40 || r.Score > 95 { t.Fatalf("score %v", r.Score) } }
func TestMetricsCount(t *testing.T) { if len(Analyze(DemoInput()).Metrics) != 4 { t.Fatal("metrics") } }
func TestExampleFile(t *testing.T) {
	data, err := os.ReadFile("exemplo/handball.json"); if err != nil { t.Fatal(err) }
	inp := DemoInput(); if err := json.Unmarshal(data, &inp); err != nil { t.Fatal(err) }
	if Analyze(inp).Score <= 0 { t.Fatal("score") }
}
func TestClampExtremes(t *testing.T) {
	inp := DemoInput(); inp.Defense = 9999
	r := Analyze(inp); if r.Score < 0 || r.Score > 100 { t.Fatalf("%v", r.Score) }
}
func TestGraficoDeterministic(t *testing.T) {
	g := GraficoSVG(); if !strings.HasPrefix(g, "<svg") || g != GraficoSVG() { t.Fatal("grafico") }
}
func TestRecTextsTrilingual(t *testing.T) {
	for _, l := range []string{"en", "pt", "es"} { if RecText(l, "rec_high") == "" || TitleText(l) == "" { t.Fatal(l) } }
}
