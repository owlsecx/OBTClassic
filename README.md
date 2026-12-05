<h1 align="center">🦉 OBTClassic</h1>

<p align="center"><b>Offline Bluetooth Classic (BR/EDR) Recon</b><br/>
device enumeration · Class-of-Device &amp; EIR decode · pairing-security assessment · HID-injection risk</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Linux-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Category-OWireless-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/License-GPL--3.0-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Go-1.22%2B-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Deps-stdlib%20only-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/OwlSec-Toolkit-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Version-1.0-0a0a0a?style=flat-square&labelColor=b30000"/>
</p>

<p align="center">
  <a href="https://github.com/owlsecx/OBTClassic/releases/tag/v1.0"><b>⬇️ Download v1.0</b></a> ·
  <a href="https://owlsec.org"><b>owlsec.org</b></a>
</p>

---

> ⚠️ **AUTHORISED USE ONLY** — Analyse only discovery data you are authorised to inspect. OBTClassic parses stored captures and uses no radio. Unauthorised use is illegal.

---

## 📌 Overview

> 🔓 **OBTClassic is fully open source.** The complete source code is published in this
> repository under the GNU GPL-3.0. Nothing is hidden: read it, build it, audit it.

OBTClassic reads a Bluetooth Classic (BR/EDR) discovery capture, enumerates the
devices, decodes Class-of-Device and EIR data, assesses each device's pairing
security and flags the ones that present an **HID keystroke-injection** risk —
all offline, with no radio.

---

## 💭 Why I built this

BLE gets all the modern tooling; Bluetooth Classic is where the old, scary stuff
lives — legacy pairing, "Just Works" keyboards, devices that will accept an HID
connection from anything. When I have a discovery capture I want to know which
devices pair insecurely and which could be driven as a keystroke-injection HID,
without putting an adapter into inquiry mode. OBTClassic decodes the CoD/EIR,
judges the pairing posture and flags the HID risk from the capture alone. That
is OBTClassic.

---

## ✨ Features

- Offline enumeration of BR/EDR devices from a discovery CSV
- **Class-of-Device** and **EIR** decoding
- **Pairing-security assessment** (legacy vs SSP, Just Works, etc.)
- **HID keystroke-injection** risk flagging
- Findings graded with MITRE ATT&CK mapping
- Synthetic discovery-CSV generator for lab testing
- Reports: TXT / JSON / Markdown / CSV / SARIF; interactive menu + CLI
- `--analyze` exits `3` on HIGH/CRITICAL (CI-friendly)

---

## ⚙️ Requirements

- **Linux**
- From source: Go 1.22 or newer (standard library only)

---

## 📥 Install / Download

**Prebuilt Linux x86-64 binary** — download `OBTClassic` from the
[v1.0 release](https://github.com/owlsecx/OBTClassic/releases/tag/v1.0):

```bash
chmod +x OBTClassic
./OBTClassic
```

**From source:**

```bash
git clone https://github.com/owlsecx/OBTClassic.git
cd OBTClassic
go build -o OBTClassic .
./OBTClassic
```

---

## 🚀 Usage

```bash
OBTClassic                               # interactive menu
OBTClassic --demo
OBTClassic --generate --out scan.csv
OBTClassic --analyze scan.csv --json
OBTClassic --analyze scan.csv --save report.sarif
```

---

## 🗂️ Project layout

A single Go module (`package main`), standard library only:

```
app.go
banner.go
cli.go
config.go
doc.go
format.go
help.go
input.go
main.go
modules.go
report.go
settings.go
ui.go
```

---

## 🔍 Transparency

OBTClassic is fully open source: the complete code is in this repository, so you can read
exactly what it does. **No telemetry, no analytics, no licence check-in.** It uses
only the Go standard library. Verify it yourself — read the source.

Release signing, GPL compliance and vulnerability reporting:
[**TRUST.md**](https://github.com/owlsecx/owl-os/blob/main/TRUST.md)

---

## 🤝 Feedback

Found a bug or have an idea? Open an
[issue](https://github.com/owlsecx/OBTClassic/issues). Pull requests are welcome.

---

## 📦 Part of OwlSec Toolkit

OBTClassic is part of the **OwlSec Toolkit**: 275+ original security and privacy tools,
shipped in [Owl OS](https://github.com/owlsecx/owl-os).

🔗 [owlsec.org](https://owlsec.org)

---

## ©️ License

© 2026 Khaled.s.Haddad / Owlsec LLC

Released under the [GNU General Public License v3.0](LICENSE).
