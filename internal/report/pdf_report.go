package report

import (
	"fmt"
	"strconv"

	"github.com/go-pdf/fpdf"

	"cloudscan/internal/model"
)

func drawKPIs(pdf *fpdf.Fpdf, scan model.ScanJSON) {
	pub := 0
	rest := 0
	for _, a := range scan.CloudAssets {
		if a.Public {
			pub++
		} else if a.Status == "restricted" {
			rest++
		}
	}
	drawCard(pdf, 12, 36, "Spidered pages", strconv.Itoa(scan.Spider.PagesCrawled))
	drawCard(pdf, 76, 36, "Cloud assets", strconv.Itoa(len(scan.CloudAssets)))
	if pub > 0 {
		drawCard(pdf, 140, 36, "Public listable", strconv.Itoa(pub))
	}
	pdf.SetY(58)
	_ = rest
}

func drawExecutive(pdf *fpdf.Fpdf, scan model.ScanJSON) {
	section(pdf, "Executive Summary")
	pdf.SetFont(reportFontFamily, "", 10)
	txt := fmt.Sprintf(
		"Cloudscan spidered %d pages (depth %d), extracted cloud signals from DOM + network (including XHR/fetch), ran curated domain×suffix bucket name probes, and validated public listing exposure for AWS S3, Azure Blob, and DigitalOcean Spaces.",
		scan.Spider.PagesCrawled,
		scan.Spider.Depth,
	)
	pdf.MultiCell(0, 5, pdfText(txt), "", "L", false)
	pdf.Ln(2)
}

func drawPublicSection(pdf *fpdf.Fpdf, scan model.ScanJSON) {
	rows := make([]model.CloudAsset, 0)
	for _, a := range scan.CloudAssets {
		if a.Public {
			rows = append(rows, a)
		}
	}
	if len(rows) == 0 {
		return
	}
	section(pdf, "Public Buckets/Containers (max 20 listed entries each)")
	for i, a := range rows {
		if i >= 20 {
			break
		}
		drawAssetCard(pdf, a, true)
	}
}

func drawRestrictedSection(pdf *fpdf.Fpdf, scan model.ScanJSON) {
	if pdf.GetY() > 230 {
		pdf.AddPage()
	}
	section(pdf, "Restricted/Non-public Buckets")
	wP, wT, wN, wS := 26.0, 34.0, 86.0, 40.0
	pdf.SetFont(reportFontFamily, "B", 9)
	pdf.SetFillColor(5, 150, 105)
	pdf.SetTextColor(255, 255, 255)
	pdf.CellFormat(wP, 7, "Provider", "1", 0, "L", true, 0, "")
	pdf.CellFormat(wT, 7, "Type", "1", 0, "L", true, 0, "")
	pdf.CellFormat(wN, 7, "Name/Endpoint", "1", 0, "L", true, 0, "")
	pdf.CellFormat(wS, 7, "Status", "1", 1, "L", true, 0, "")
	pdf.SetFont(reportFontFamily, "", 8)
	pdf.SetTextColor(17, 24, 39)

	count := 0
	for _, a := range scan.CloudAssets {
		if a.Public {
			continue
		}
		if count >= 40 {
			break
		}
		name := a.Name
		if name == "" {
			name = a.Endpoint
		}
		pdf.SetTextColor(6, 95, 70)
		pdf.CellFormat(wP, 6, fitText(pdf, a.Provider, wP-2), "1", 0, "L", false, 0, "")
		pdf.SetTextColor(17, 24, 39)
		pdf.CellFormat(wT, 6, fitText(pdf, a.Type, wT-2), "1", 0, "L", false, 0, "")
		pdf.CellFormat(wN, 6, fitText(pdf, name, wN-2), "1", 0, "L", false, 0, "")
		pdf.SetTextColor(6, 95, 70)
		pdf.CellFormat(wS, 6, fitText(pdf, a.Status, wS-2), "1", 1, "L", false, 0, "")
		pdf.SetTextColor(17, 24, 39)
		count++
	}
	if count == 0 {
		pdf.CellFormat(wP+wT+wN+wS, 6, "No restricted assets found.", "1", 1, "L", false, 0, "")
	}
}

func drawAssetCard(pdf *fpdf.Fpdf, a model.CloudAsset, public bool) {
	if pdf.GetY()+38 > 285 {
		pdf.AddPage()
	}
	banner := fmt.Sprintf(" %s | %s | %s", a.Provider, a.Type, a.Name)
	pdf.SetFont(reportFontFamily, "B", 9)
	if public {
		pdf.SetFillColor(220, 38, 38)
	} else {
		pdf.SetFillColor(5, 150, 105)
	}
	pdf.SetTextColor(255, 255, 255)
	pdf.CellFormat(186, 7, fitText(pdf, banner, 184), "1", 1, "L", true, 0, "")

	pdf.SetTextColor(17, 24, 39)
	pdf.SetFont(reportFontFamily, "", 8)
	pdf.CellFormat(186, 6, "Endpoint: "+fitText(pdf, a.Endpoint, 170), "1", 1, "L", false, 0, "")
	pdf.CellFormat(186, 6, "Status: "+pdfText(a.Status), "1", 1, "L", false, 0, "")

	if len(a.ListedItems) == 0 {
		pdf.CellFormat(186, 6, "Listed entries: none", "1", 1, "L", false, 0, "")
		pdf.Ln(2)
		return
	}
	for i, it := range a.ListedItems {
		if i >= 20 {
			break
		}
		line := fmt.Sprintf("- [%s] %s", it.Kind, it.Name)
		pdf.CellFormat(186, 5, fitText(pdf, line, 184), "1", 1, "L", false, 0, "")
	}
	pdf.Ln(2)
}
