package report

import (
	"strings"
	"unicode/utf8"

	"github.com/go-pdf/fpdf"
)

const reportMonoFamily = "CloudscanMono"

var reportFontFamily = "Courier"

func configureReportFont(pdf *fpdf.Fpdf) string {
	if len(jetBrainsMonoRegular) == 0 {
		return "Courier"
	}
	pdf.AddUTF8FontFromBytes(reportMonoFamily, "", jetBrainsMonoRegular)
	bold := jetBrainsMonoBold
	if len(bold) == 0 {
		bold = jetBrainsMonoRegular
	}
	pdf.AddUTF8FontFromBytes(reportMonoFamily, "B", bold)
	italic := jetBrainsMonoItalic
	if len(italic) == 0 {
		italic = jetBrainsMonoRegular
	}
	pdf.AddUTF8FontFromBytes(reportMonoFamily, "I", italic)
	return reportMonoFamily
}

func drawHeader(pdf *fpdf.Fpdf) {
	pdf.SetFillColor(15, 23, 42)
	pdf.Rect(0, 0, 210, 30, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont(reportFontFamily, "B", 20)
	pdf.SetXY(12, 8)
	pdf.CellFormat(0, 8, "Cloudscan Report", "", 1, "L", false, 0, "")
	pdf.SetFont(reportFontFamily, "", 10)
	pdf.SetX(12)
	pdf.CellFormat(0, 6, "Cloud asset discovery and exposure", "", 1, "L", false, 0, "")
	pdf.SetTextColor(17, 24, 39)
}

func section(pdf *fpdf.Fpdf, title string) {
	pdf.SetFont(reportFontFamily, "B", 12)
	pdf.SetTextColor(17, 24, 39)
	pdf.CellFormat(0, 7, title, "", 1, "L", false, 0, "")
}

func drawCard(pdf *fpdf.Fpdf, x, y float64, title, value string) {
	pdf.SetFillColor(248, 250, 252)
	pdf.SetDrawColor(203, 213, 225)
	pdf.RoundedRect(x, y, 56, 18, 2, "1234", "DF")
	pdf.SetXY(x+2.5, y+2)
	pdf.SetTextColor(71, 85, 105)
	pdf.SetFont(reportFontFamily, "", 8)
	pdf.CellFormat(52, 4, title, "", 1, "L", false, 0, "")
	pdf.SetX(x + 2.5)
	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont(reportFontFamily, "B", 14)
	pdf.CellFormat(52, 8, value, "", 1, "L", false, 0, "")
}

func fitText(pdf *fpdf.Fpdf, s string, maxW float64) string {
	s = pdfText(s)
	if pdf.GetStringWidth(s) <= maxW {
		return s
	}
	ellipsis := "..."
	ew := pdf.GetStringWidth(ellipsis)
	if ew >= maxW {
		return ellipsis
	}
	runes := []rune(s)
	lo, hi := 0, len(runes)
	best := ""
	for lo <= hi {
		mid := (lo + hi) / 2
		candidate := string(runes[:mid]) + ellipsis
		if pdf.GetStringWidth(candidate) <= maxW {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if best == "" {
		if utf8.RuneCountInString(s) > 1 {
			return string([]rune(s)[:1]) + ellipsis
		}
		return ellipsis
	}
	return best
}

func pdfText(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.Join(strings.Fields(s), " ")
	return strings.NewReplacer(
		"\u2014", "-",
		"\u2013", "-",
		"\u2022", "*",
		"\u2026", "...",
		"\u00a0", " ",
	).Replace(s)
}
