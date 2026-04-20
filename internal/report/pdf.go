package report

import (
	"path/filepath"

	"github.com/go-pdf/fpdf"

	"cloudscan/internal/model"
)

func WritePDF(scan model.ScanJSON, outDir string) (string, error) {
	out := filepath.Join(outDir, "cloudscan-report.pdf")
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(12, 12, 12)
	pdf.SetAutoPageBreak(true, 12)
	reportFontFamily = configureReportFont(pdf)
	pdf.AddPage()

	drawHeader(pdf)
	drawKPIs(pdf, scan)
	drawExecutive(pdf, scan)
	drawPublicSection(pdf, scan)
	drawRestrictedSection(pdf, scan)

	if err := pdf.OutputFileAndClose(out); err != nil {
		return "", err
	}
	return out, nil
}
