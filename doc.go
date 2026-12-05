// OBTClassic — offline Bluetooth Classic (BR/EDR) recon with pairing-security
// assessment.
//
// Parses a Bluetooth Classic capture / scan output you already collected,
// enumerates devices, decodes Class-of-Device and EIR data, assesses the
// pairing security and flags HID keystroke-injection risk. It reads captures
// only — it never scans, pairs with or transmits to any radio.
//
// Author  : khaled.s.haddad
// Website : owlsec.org
// License : GPL-3.0
// Go      : 1.21+ (standard library only)
package main
