package main

import (
	"fmt"
	"sort"
	"strings"
)

func convert(rep *engReport, op, target string) *Report {
	r := newReport(op, target)
	for _, k := range summaryKeys(rep.Summary) {
		r.Add(strings.ReplaceAll(k, "_", " "), rep.Summary[k])
	}
	for _, f := range rep.Findings {
		r.AddFinding(Finding{
			ID: f.ID, Severity: strings.ToUpper(f.Severity), Title: f.Title,
			Subject: f.Entity, Description: f.Detail, Remediation: f.Remediation, ATTCK: f.MITRE,
		})
	}
	if strings.TrimSpace(rep.TextBody) != "" {
		r.Body = rep.TextBody
	}
	r.Note("Offline analysis of a stored capture — OBeaconFlood transmits no frames.")
	return r
}

func pairingFindings(res *bcResult) []Finding {
	if res == nil {
		return nil
	}
	var addrs []string
	for a := range res.Devices {
		addrs = append(addrs, a)
	}
	sort.Strings(addrs)
	var out []Finding
	hid, audio, xfer := 0, 0, 0
	for _, a := range addrs {
		d := res.Devices[a]
		ent := a
		if d.Name != "" {
			ent = a + " (" + d.Name + ")"
		}
		switch {
		case d.Major == "Peripheral" && (strings.Contains(d.Minor, "Keyboard") || d.Minor == "Combo"):
			hid++
			out = append(out, Finding{ID: "BT-HID-KEYBOARD", Severity: SevHigh,
				Title: "BR/EDR HID keyboard — keystroke injection / sniffing risk", Subject: ent,
				Description: "Bluetooth-Classic HID keyboards commonly fall back to legacy pairing or weak SSP; an attacker in range can inject keystrokes or sniff input (KNOB/BIAS-class and legacy-HID attacks).",
				ATTCK:       []string{"T1200", "T1557"},
				Remediation: "Require Secure Simple Pairing with MITM protection; disable legacy pairing; keep the device non-discoverable when paired."})
		case d.Major == "Peripheral" && strings.Contains(d.Minor, "Pointing"):
			hid++
			out = append(out, Finding{ID: "BT-HID-POINTING", Severity: SevMedium,
				Title: "BR/EDR HID pointing device — input MITM risk", Subject: ent,
				Description: "Classic HID pointing devices may use weak pairing, allowing input sniffing or spoofing in range.",
				ATTCK:       []string{"T1200"},
				Remediation: "Prefer devices with SSP + MITM; avoid legacy-pairing mice in sensitive areas."})
		case d.Major == "Imaging" || containsAny(d.Minor, "Printer", "Scanner"):
			xfer++
			out = append(out, Finding{ID: "BT-XFER-SERVICE", Severity: SevLow,
				Title: "Imaging/transfer device exposes file services", Subject: ent,
				Description: "Imaging/printing devices often expose OBEX/OPP/BPP services that can leak or accept files if left open.",
				ATTCK:       []string{"T1040"},
				Remediation: "Disable unused OBEX/OPP services; require authentication for transfers."})
		case d.Major == "Audio/Video":
			audio++ // engine already files a legacy-audio finding; counted for the scorecard only
		}
	}
	if hid > 0 || xfer > 0 {
		out = append(out, Finding{ID: "BT-PAIRING-POSTURE", Severity: SevInfo,
			Title: "Pairing-exposure scorecard", Subject: res.Target,
			Description: fmt.Sprintf("Pairing exposure across %d device(s): %d HID (injection/sniff), %d audio (legacy pairing), %d transfer/imaging. Review HID and transfer devices first.",
				len(res.Devices), hid, audio, xfer),
			ATTCK: []string{"T1200"}})
	}
	return out
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func analyzeBT(path string, demo bool) (*Report, error) {
	var rep *engReport
	src := path
	if demo {
		rep = bcDemoReport()
		src = "synthetic-demo"
	} else {
		var err error
		rep, err = bcAnalyzePath(path)
		if err != nil {
			return nil, err
		}
	}
	r := convert(rep, "BT Classic Enumeration", src)
	for _, f := range pairingFindings(bcState) {
		r.AddFinding(f)
	}
	return r, nil
}
