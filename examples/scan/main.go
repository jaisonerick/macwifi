// Example: scan once, print everything.
//
//	go run ./examples/scan                 # scan only
//	go run ./examples/scan --password SSID # look up a saved password
package main

import (
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/jaisonerick/macwifi"
)

func main() {
	showPw := flag.String("password", "", "look up Keychain password for this SSID and print it")
	flag.Parse()

	ctx := context.Background()

	if *showPw != "" {
		pw, err := macwifi.Password(ctx, *showPw, macwifi.OnKeychainAccess(func(ssid string) {
			fmt.Fprintf(os.Stderr, "→ macOS may prompt for Keychain access to %q\n", ssid)
		}))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if pw == "" {
			fmt.Fprintln(os.Stderr, "no saved password for", *showPw)
			os.Exit(2)
		}
		fmt.Println(pw)
		return
	}

	nets, err := macwifi.Scan(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "scan:", err)
		os.Exit(1)
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "SSID\tRSSI\tCH\tBAND\tWIDTH\tSEC\tRSN (auth/unicast/group)\tBSSID\tFLAGS")
	for _, n := range nets {
		ies := parseInformationElements(n.InformationElements)
		fmt.Fprintf(tw, "%s\t%d\t%d\t%s\t%d\t%s\t%s\t%s\t%s\n",
			n.SSID, n.RSSI, n.Channel, n.ChannelBand, n.ChannelWidth,
			n.Security, rsnSummary(ies), n.BSSID, networkFlags(n))
	}
	tw.Flush()
}

func networkFlags(n macwifi.Network) string {
	flags := ""
	if n.Current {
		flags += "C"
	}
	if n.Saved {
		flags += "S"
	}
	return flags
}

func rsnSummary(ies map[byte][][]byte) string {
	for _, payload := range ies[48] {
		if summary := parseRSN(payload); summary != "" {
			return summary
		}
	}
	return "-"
}

func parseRSN(data []byte) string {
	if len(data) < 8 {
		return ""
	}
	group := suiteName(data[2:6], cipherSuites)
	offset := 6

	pairwise, next, ok := parseSuiteList(data, offset, cipherSuites)
	if !ok {
		return ""
	}
	akms, next, ok := parseSuiteList(data, next, akmSuites)
	if !ok {
		return ""
	}

	return fmt.Sprintf("%s/%s/%s",
		strings.Join(akms, "+"), strings.Join(pairwise, "+"), group)
}

func parseSuiteList(data []byte, offset int, names map[byte]string) ([]string, int, bool) {
	if offset > len(data) {
		return nil, 0, false
	}
	if len(data[offset:]) < 2 {
		return nil, 0, false
	}
	count := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
	offset += 2
	if len(data[offset:]) < count*4 {
		return nil, 0, false
	}
	suites := make([]string, 0, count)
	for i := 0; i < count; i++ {
		suites = append(suites, suiteName(data[offset:offset+4], names))
		offset += 4
	}
	return suites, offset, true
}

func suiteName(suite []byte, names map[byte]string) string {
	if len(suite) != 4 {
		return "?"
	}
	if suite[0] == 0x00 && suite[1] == 0x0f && suite[2] == 0xac {
		if name, ok := names[suite[3]]; ok {
			return name
		}
	}
	return fmt.Sprintf("%02x-%02x-%02x:%d", suite[0], suite[1], suite[2], suite[3])
}

func parseInformationElements(data []byte) map[byte][][]byte {
	ies := make(map[byte][][]byte)
	for i := 0; i+2 <= len(data); {
		id := data[i]
		n := int(data[i+1])
		i += 2
		if i+n > len(data) {
			break
		}
		payload := data[i : i+n]
		i += n
		ies[id] = append(ies[id], payload)
	}
	return ies
}

var cipherSuites = map[byte]string{
	0:  "USE-GROUP",
	1:  "WEP40",
	2:  "TKIP",
	4:  "CCMP",
	5:  "WEP104",
	6:  "BIP-CMAC",
	8:  "GCMP",
	9:  "GCMP-256",
	10: "CCMP-256",
	11: "BIP-GMAC",
	12: "BIP-GMAC-256",
	13: "BIP-CMAC-256",
}

var akmSuites = map[byte]string{
	1:  "802.1X",
	2:  "PSK",
	3:  "FT-802.1X",
	4:  "FT-PSK",
	5:  "802.1X-SHA256",
	6:  "PSK-SHA256",
	8:  "SAE",
	9:  "FT-SAE",
	11: "802.1X-SUITE-B",
	12: "802.1X-SUITE-B-192",
	13: "FT-802.1X-SHA384",
	18: "OWE",
}
