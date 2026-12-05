package main

import (
	"context"
	"fmt"
)

func moduleAnalyze(ctx context.Context) {
	printHeader("Analyze BT Classic Discovery CSV")
	hintMsg("Feed a BR/EDR discovery CSV: BDADDR,COD,Name,RSSI,EIR")
	p := askFile("Discovery CSV file")
	r, err := analyzeBT(cleanPath(p), false)
	if !handleErr(err) {
		return
	}
	finishReport(r)
}

func moduleGenerate(ctx context.Context) {
	printHeader("Generate Synthetic Discovery CSV (offline)")
	warnMsg("Writes a synthetic BR/EDR discovery CSV — no radio is used.")
	data := []byte(bcSynthCSV())
	okMsg(fmt.Sprintf("Crafted synthetic discovery CSV (%d bytes).", len(data)))
	p := saveToLocation(data, "obtclassic_synth.csv")
	if p != "" {
		logResult("Generate CSV", p, "synthetic BR/EDR discovery CSV")
		if askYN("Analyze it now?", true) {
			if r, err := analyzeBT(p, false); handleErr(err) {
				finishReport(r)
			}
		}
	}
}

func moduleDemo(ctx context.Context) {
	printHeader("Synthetic Demo")
	r, _ := analyzeBT("", true)
	finishReport(r)
}

var menuItems []menuItem

func init() {
	menuItems = []menuItem{
		{"1", cGreen, "Analyze CSV", "Enumerate BR/EDR devices from a CSV", moduleAnalyze},
		{"2", cMagenta, "Generate CSV", "Write a synthetic discovery CSV (offline)", moduleGenerate},
		{"3", cCyan, "Demo", "Run the analyzer on a synthetic capture", moduleDemo},
		{"S", cYellow, "Settings", "Rows", moduleSettings},
		{"H", cYellow, "History", "View & search past runs", showHistory},
		{"?", cBlue, "Help", "Usage guide", showHelp},
		{"X", cRed, "Exit", "", nil},
	}
}

func toolHelp(h helpBox) {
	h.Hdr("WHAT IT DOES")
	h.Rows("Offline Bluetooth-Classic (BR/EDR) recon. It parses a device-discovery",
		"CSV you already collected (BDADDR,COD,Name,RSSI,EIR), decodes the Class-of-",
		"Device into major/minor type and service classes, reads EIR records,",
		"resolves the OUI vendor and classifies each device, then flags exposure.",
		"It can also write a synthetic discovery CSV for testing.")
	h.End()
	h.Hdr("IMPORTANT")
	h.Rows("OBTClassic uses no radio. It reads a CSV and writes files to disk — it",
		"never scans, pairs with, or transmits to any Bluetooth device.")
	h.End()
	h.Hdr("CLI USAGE  (scripting)")
	h.Rows("OBTClassic --help",
		"OBTClassic --analyze devices.csv --json   (exit 3 on HIGH/CRITICAL)",
		"OBTClassic --generate --out synth.csv",
		"OBTClassic --demo")
	h.End()
}
