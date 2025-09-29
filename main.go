package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// readKeyValues reads key=value lines from file (ignores empty/#).
func readKeyValues(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	m := map[string]string{}
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		kv := strings.SplitN(line, "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(kv[0]))
		v := strings.TrimSpace(kv[1])
		m[k] = v
	}
	return m, s.Err()
}

// readLines reads non-empty, non-comment lines.
func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	var out []string
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out, s.Err()
}

// renderProgress prints a single-line progress bar and stays on the same line.
func renderProgress(done, total int) {
	if total <= 0 {
		return
	}
	const width = 40
	pct := float64(done) / float64(total)
	fill := int(pct * float64(width))
	if fill > width {
		fill = width
	}
	bar := strings.Repeat("#", fill) + strings.Repeat("-", width-fill)
	// pad to clear leftovers if next print is shorter
	line := fmt.Sprintf("[%s] %3.0f%%  (%d/%d)  ", bar, pct*100, done, total)
	// \r carriage return -> rewrite same line
	fmt.Printf("\r%s", line)
	if done == total {
		// add newline when finished so next prints start cleanly
		fmt.Print("\n")
	}
}

// clearProgress clears the progress line before printing final messages.
func clearProgress() {
	// overwrite current line with spaces then return carriage
	const clearWidth = 120
	fmt.Printf("\r%s\r", strings.Repeat(" ", clearWidth))
}

func main() {
	partsPath := flag.String("parts", "part_list.txt", "Input part list (one per line)")
	settingsPath := flag.String("settings", "settings.txt", "Credentials file (client_id=..., client_secret=...)")
	base := flag.String("base", defaultBaseURL, "API base URL (use https://sandbox-api.digikey.com for sandbox)")
	flag.Parse()

	// Show banner + wait for Enter to start.
	fmt.Println("Digi-Key Product Dump (v4)")
	fmt.Println("- parts:", *partsPath)
	fmt.Println("- settings:", *settingsPath)
	fmt.Println("- base:", *base)

	fmt.Print("Press Enter to start...")
	fmt.Scanln()

	// Load settings.
	kv, err := readKeyValues(*settingsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read settings:", err)
		os.Exit(2)
	}
	clientID := kv["client_id"]
	clientSecret := kv["client_secret"]
	if clientID == "" || clientSecret == "" {
		fmt.Fprintln(os.Stderr, "settings.txt must contain client_id= and client_secret=")
		os.Exit(2)
	}

	// Load parts.
	parts, err := readLines(*partsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read parts:", err)
		os.Exit(2)
	}
	if len(parts) == 0 {
		fmt.Fprintln(os.Stderr, "part_list.txt is empty")
		os.Exit(2)
	}

	// Prepare client and CSV.
	c := NewDKClient(clientID, clientSecret, *base)
	ts := time.Now().Format("20060102_150405")
	outName := fmt.Sprintf("digikey_%s.csv", ts)
	outPath := filepath.Clean(outName)
	f, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "create csv:", err)
		os.Exit(2)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()

	// Header.
	header := []string{"Input", "ProductDescription", "ManufacturerName", "ProductStatus", "OperatingTemperature", "MountingType", "PackageCase", "RohsStatus"}
	if err := w.Write(header); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	// Process with progress bar.
	total := len(parts)
	for i, p := range parts {
		res, dkpn, err := c.LookupProduct(p)
		_ = dkpn // reserved for future
		if err != nil || res == nil || res.Product == nil {
			_ = w.Write([]string{p, "", "", "", "", "", "", ""})
			renderProgress(i+1, total)
			time.Sleep(150 * time.Millisecond)
			continue
		}

		prod := res.Product
		desc, mfr, status := "", "", ""
		if prod.Description != nil {
			desc = prod.Description.ProductDescription
		}
		if prod.Manufacturer != nil {
			mfr = prod.Manufacturer.Name
		}
		if prod.ProductStatus != nil {
			status = prod.ProductStatus.Status
		}
		otemp := FindParamValue(prod.Parameters, "Operating Temperature")
		mount := FindParamValue(prod.Parameters, "Mounting Type")
		pkg := FindParamValue(prod.Parameters, "Package / Case")
		rohs := ""
		if prod.Classifications != nil {
			rohs = prod.Classifications.RohsStatus
		}

		_ = w.Write([]string{p, desc, mfr, status, otemp, mount, pkg, rohs})
		renderProgress(i+1, total)
		// gentle pacing
		time.Sleep(150 * time.Millisecond)
	}
	if err := w.Error(); err != nil {
		fmt.Fprintln(os.Stderr, "csv write:", err)
		os.Exit(2)
	}
	clearProgress()
	fmt.Println("CSV file:", outPath)
	fmt.Print("Press Enter to save data and exit...")
	fmt.Scanln()
	// time.Sleep(3 * time.Second)
}
