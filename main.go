package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/xuri/excelize/v2"
)

// extractID pulls the number after the last dash in the filename stem.
// e.g. "SURAT KETERANGAN HASIL PENILAIAN MANDIRI 2026_1-42" → "42"
var reDashID = regexp.MustCompile(`-(\d+)$`)

func extractID(stem string) string {
	m := reDashID.FindStringSubmatch(strings.TrimSpace(stem))
	if m == nil {
		return ""
	}
	return m[1]
}

func main() {
	xlsxPath := flag.String("xlsx", "", "Path to the Excel file (required)")
	pdfDir := flag.String("dir", ".", "Directory containing PDF files")
	sheet := flag.String("sheet", "", "Sheet name (default: first sheet)")
	idCol := flag.String("id-col", "A", "Column letter with the numeric ID")
	nameCol := flag.String("name-col", "B", "Column letter with the new name")
	headerRows := flag.Int("header-rows", 1, "Number of header rows to skip")
	dryRun := flag.Bool("dry-run", false, "Preview without renaming")
	flag.Parse()

	if *xlsxPath == "" {
		flag.Usage()
		log.Fatal("\nError: -xlsx is required")
	}

	mapping, err := loadMapping(*xlsxPath, *sheet, *idCol, *nameCol, *headerRows)
	if err != nil {
		log.Fatalf("Failed to read Excel file: %v", err)
	}
	fmt.Printf("Loaded %d entries from Excel.\n\n", len(mapping))

	entries, err := os.ReadDir(*pdfDir)
	if err != nil {
		log.Fatalf("Cannot read directory %q: %v", *pdfDir, err)
	}

	renamed, skipped, notFound := 0, 0, 0

	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".pdf") {
			continue
		}

		stem := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		id := extractID(stem)

		if id == "" {
			fmt.Printf("  [skip] %-50s — no trailing -<number> found\n", entry.Name())
			skipped++
			continue
		}

		newName, ok := mapping[id]
		if !ok {
			fmt.Printf("  [?]    %-50s — ID %q not found in Excel\n", entry.Name(), id)
			notFound++
			continue
		}

		newName = sanitize(newName)
		if newName == "" {
			fmt.Printf("  [skip] %-50s — mapped name is empty after sanitising\n", entry.Name())
			skipped++
			continue
		}

		oldPath := filepath.Join(*pdfDir, entry.Name())
		newPath := uniquePath(filepath.Join(*pdfDir, newName+".pdf"))

		if *dryRun {
			fmt.Printf("  [dry]  %s\n         → %s\n", entry.Name(), filepath.Base(newPath))
			renamed++
			continue
		}

		if err := os.Rename(oldPath, newPath); err != nil {
			fmt.Printf("  [err]  %-50s — %v\n", entry.Name(), err)
			skipped++
			continue
		}
		fmt.Printf("  [ok]   %s\n         → %s\n", entry.Name(), filepath.Base(newPath))
		renamed++
	}

	fmt.Printf("\nDone: %d renamed, %d skipped, %d not found in Excel.\n", renamed, skipped, notFound)
}

func loadMapping(xlsxPath, sheetName, idColLetter, nameColLetter string, headerRows int) (map[string]string, error) {
	f, err := excelize.OpenFile(xlsxPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if sheetName == "" {
		sheetName = f.GetSheetName(0)
	}
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("sheet %q: %w", sheetName, err)
	}

	idIdx, err := excelize.ColumnNameToNumber(strings.ToUpper(idColLetter))
	if err != nil {
		return nil, fmt.Errorf("invalid id-col %q: %w", idColLetter, err)
	}
	nameIdx, err := excelize.ColumnNameToNumber(strings.ToUpper(nameColLetter))
	if err != nil {
		return nil, fmt.Errorf("invalid name-col %q: %w", nameColLetter, err)
	}
	idIdx--
	nameIdx--

	mapping := make(map[string]string)
	for rowNum, row := range rows {
		if rowNum < headerRows {
			continue
		}
		id := cellValue(row, idIdx)
		name := cellValue(row, nameIdx)
		if id == "" {
			continue
		}
		// Strip any decimal suffix Excel adds to integers (e.g. "42.0" → "42")
		if dot := strings.Index(id, "."); dot != -1 {
			id = id[:dot]
		}
		mapping[strings.TrimSpace(id)] = name
	}
	return mapping, nil
}

func cellValue(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

var (
	illegalChars = regexp.MustCompile(`[<>:"/\\|?*]`)
	multiSpace   = regexp.MustCompile(`\s+`)
	multiDash    = regexp.MustCompile(`-{2,}`)
)

func sanitize(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	s = illegalChars.ReplaceAllString(s, "-")
	s = multiSpace.ReplaceAllString(s, " ")
	s = multiDash.ReplaceAllString(s, "-")
	s = strings.Trim(s, " -.")
	if len(s) > 200 {
		s = strings.TrimSpace(s[:200])
	}
	return s
}

func uniquePath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}
