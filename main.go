// ARA 1188 Loneliness Support — local/private, stdlib only.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func show(s Support, lang string) {
	title := map[string]string{
		"pt": "ARA 1188 — Apoio de Solidão (demo, 2026-12-17)",
		"es": "ARA 1188 — Apoyo en la Soledad (demo, 2026-12-17)",
	}[lang]
	if title == "" {
		title = "ARA 1188 — Loneliness Support (demo, 2026-12-17)"
	}
	fmt.Println(title)
	fmt.Printf("level %s · breathing in %d hold %d out %d x%d\n",
		s.Level, s.Breathing.Inhale, s.Breathing.Hold, s.Breathing.Exhale, s.Breathing.Cycles)
	fmt.Printf("steps: %v\n", s.Steps)
	for _, p := range s.Reconnect {
		fmt.Printf("- %-10s score %3.0f · %d days since contact · %s\n", p.Name, p.Score, p.LastContactDays, p.Channel)
	}
	fmt.Println("Note: gentle self-support, not therapy or a crisis service; if unsafe, seek local emergency/crisis line or a trusted person now.")
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1188 1.0.0")
	case "demo":
		s, _ := SupportPlan(DemoCheckin())
		show(s, lang)
	case "support", "apoio":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1188 support exemplo/checkin.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			panic(err)
		}
		var in Checkin
		if err := json.Unmarshal(raw, &in); err != nil {
			panic(err)
		}
		s, err := SupportPlan(in)
		if err != nil {
			panic(err)
		}
		show(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoCheckin())), 0o644); err != nil {
			panic(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 1188 Loneliness Support at http://127.0.0.1:11880")
		panic(http.ListenAndServe("127.0.0.1:11880", handler()))
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | support <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
