package app

import (
	"fmt"
	"os"

	"cloudscan/internal/model"
	"cloudscan/internal/output"

	"github.com/charmbracelet/lipgloss"
	lgtable "github.com/charmbracelet/lipgloss/table"
)

func PrintSummary(result model.ScanResult, paths output.Paths) {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")).Render("cloudscan summary")
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("230")).Background(lipgloss.Color("24")).Padding(0, 1)
	cellStyle := lipgloss.NewStyle().Padding(0, 1)
	oddRowStyle := lipgloss.NewStyle().Background(lipgloss.Color("236"))

	rows := [][]string{
		{"Domain", result.Metadata.Domain},
		{"Elapsed", result.Metadata.Elapsed},
		{"Spidered pages", fmt.Sprintf("%d", result.SpiderPages)},
		{"Collected URLs", fmt.Sprintf("%d", result.SpiderURLs)},
		{"Step1 cloud assets", fmt.Sprintf("%d", result.Step1Assets)},
		{"cloud_enum signals", fmt.Sprintf("%d", result.CloudEnumSignals)},
		{"Final cloud assets", fmt.Sprintf("%d", result.CloudAssets)},
	}
	if result.PublicAssets > 0 {
		rows = append(rows, []string{"Public listable", fmt.Sprintf("%d", result.PublicAssets)})
	}
	rows = append(rows,
		[]string{"Restricted", fmt.Sprintf("%d", result.RestrictedAssets)},
		[]string{"Scan JSON", paths.Scan},
		[]string{"Summary JSON", paths.Summary},
		[]string{"PDF Report", paths.PDF},
	)

	fmt.Fprintln(os.Stdout)
	fmt.Fprintln(os.Stdout, title)
	fmt.Fprintln(os.Stdout,
		lgtable.New().
			Border(lipgloss.NormalBorder()).
			BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
			Headers("Metric", "Value").
			Rows(rows...).
			StyleFunc(func(row, col int) lipgloss.Style {
				if row == 0 {
					return headerStyle
				}
				style := cellStyle
				if row%2 == 0 {
					style = style.Inherit(oddRowStyle)
				}
				if col == 0 {
					return style.Bold(true)
				}
				return style
			}),
	)
}
