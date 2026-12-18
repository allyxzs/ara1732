package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func langOf(args []string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" && (args[i+1] == "en" || args[i+1] == "pt" || args[i+1] == "es") { return args[i+1] }
	}
	return "en"
}
func main() {
	args := os.Args[1:]
	lang := langOf(args)
	if len(args) == 0 { fmt.Fprintln(os.Stderr, "usage: ara1732 <demo [--lang en|pt|es]|plan <file.json>|grafico [out.svg]|serve|--version>"); os.Exit(1) }
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1732 1.0.0")
	case "demo":
		PrintReport(Analyze(DemoInput()), lang)
	case "plan":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1732 plan <file.json>"); os.Exit(1) }
		data, err := os.ReadFile(args[1])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		inp := DemoInput()
		if err := json.Unmarshal(data, &inp); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		PrintReport(Analyze(inp), lang)
	case "grafico":
		if len(args) >= 2 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			fmt.Println("wrote", args[1])
		} else { fmt.Print(GraficoSVG()) }
	case "serve":
		if err := serve(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1732 <demo [--lang en|pt|es]|plan <file.json>|grafico [out.svg]|serve|--version>"); os.Exit(1)
	}
}
