package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func show(r Result) {
	fmt.Println("ARA 2004 — Warehouse Robot Fleet Board (demo, 2026-12-18)")
	fmt.Println("verdict:", r.Verdict)
	for _, m := range r.Metrics {
		if m.Unit != "" {
			fmt.Printf("- %s: %.2f %s\n", m.Key, m.Value, m.Unit)
		} else {
			fmt.Printf("- %s: %.2f\n", m.Key, m.Value)
		}
	}
	if len(r.Warnings) == 0 {
		fmt.Println("warnings: none")
	} else {
		fmt.Print("warnings: ")
		for i, w := range r.Warnings {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Print(w)
		}
		fmt.Println()
	}
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara2004 1.0.0")
	case "demo":
		r, err := compute(demoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(r)
	case "board":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara2004 board exemplo/entrada.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		in := demoInput()
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := compute(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(r)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(chartSVG()), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | board <file.json> | grafico [out.svg] | serve | --version")
		os.Exit(2)
	}
}
