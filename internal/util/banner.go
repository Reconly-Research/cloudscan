package util

import "fmt"

const (
	reset  = "\033[0m"
	blue   = "\033[36m"
	yellow = "\033[33m"
	bold   = "\033[1m"
	dim    = "\033[2m"
)

func Banner() string {
	art := []string{
		`░█▀▀░█░░░█▀█░█░█░█▀▄░█▀▀░█▀▀░█▀█░█▀█`,
		`░█░░░█░░░█░█░█░█░█░█░▀▀█░█░░░█▀█░█░█`,
		`░▀▀▀░▀▀▀░▀▀▀░▀▀▀░▀▀░░▀▀▀░▀▀▀░▀░▀░▀░▀`,
	}

	out := "\n" + bold + blue
	for _, line := range art {
		out += line + "\n"
	}
	out += reset + dim + yellow + "Cloud resource discovery and exposure scan..." + reset + "\n"
	return out
}

func PrintBanner() {
	fmt.Print(Banner())
}
