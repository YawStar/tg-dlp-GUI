// Command versiongen renders the Windows resource JSON from VERSION.
// It uses only the Go standard library, so no extra runtime is required.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	root := flag.String("root", ".", "project root directory")
	output := flag.String("output", "build/winres/winres.json", "generated JSON output path")
	originalFilename := flag.String("original-filename", "tg-dlp-gui.exe", "Windows executable filename stored in resources")
	flag.Parse()

	if err := run(*root, *output, *originalFilename); err != nil {
		fmt.Fprintln(os.Stderr, "versiongen:", err)
		os.Exit(1)
	}
}

func run(root, output, originalFilename string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve project root: %w", err)
	}

	versionPath := filepath.Join(root, "VERSION")
	versionBytes, err := os.ReadFile(versionPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", versionPath, err)
	}
	version := strings.TrimSpace(string(versionBytes))
	validVersion := regexp.MustCompile(`^\d+\.\d+\.\d+\.\d+$`)
	if !validVersion.MatchString(version) {
		return fmt.Errorf("invalid VERSION %q; expected four numeric parts, e.g. 1.0.1.7", version)
	}

	templatePath := filepath.Join(root, "winres", "winres.json.in")
	templateBytes, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("read %s: %w", templatePath, err)
	}
	template := string(templateBytes)
	if !strings.Contains(template, "@VERSION@") {
		return fmt.Errorf("template %s does not contain @VERSION@", templatePath)
	}
	if !strings.Contains(template, "@ORIGINAL_FILENAME@") {
		return fmt.Errorf("template %s does not contain @ORIGINAL_FILENAME@", templatePath)
	}

	rendered := strings.ReplaceAll(template, "@VERSION@", version)
	rendered = strings.ReplaceAll(rendered, "@ORIGINAL_FILENAME@", filepath.Base(originalFilename))
	var check any
	if err := json.Unmarshal([]byte(rendered), &check); err != nil {
		return fmt.Errorf("rendered resource JSON is invalid: %w", err)
	}

	outputPath := output
	if !filepath.IsAbs(outputPath) {
		outputPath = filepath.Join(root, outputPath)
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(outputPath, []byte(rendered), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outputPath, err)
	}
	fmt.Printf("Generated %s (version %s)\n", outputPath, version)
	return nil
}
