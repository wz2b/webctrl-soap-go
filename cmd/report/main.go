package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	alcsoap "github.com/wz2b/webctrl-soap-go"
)

func main() {
	config, err := processArgs()
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintf(os.Stderr, "Invalid command line arguments: %s\n", err)
		os.Exit(1)
	}

	alc := alcsoap.NewSoapService(
		config.server,
		config.user,
		config.password,
	)

	if config.verbose {
		fmt.Fprintf(os.Stderr, "Server:   %s\n", config.server)
		fmt.Fprintf(os.Stderr, "Location: %s\n", config.location)
		fmt.Fprintf(os.Stderr, "Report:   %s\n", config.reportName)
	}

	if config.lines {
		if config.verbose {
			fmt.Fprintln(os.Stderr, "Method:   RunReportCSVLines")
		}

		lines, err := alc.Report.RunReportCSVLines(
			config.location,
			config.reportName,
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Report failed: %s\n", err)
			os.Exit(1)
		}

		for _, line := range lines {
			fmt.Println(line)
		}

	} else {
		if config.verbose {
			fmt.Fprintln(os.Stderr, "Method:   RunReport")
			fmt.Fprintf(os.Stderr, "Format:   %s\n", config.extension)
		}

		report, err := alc.Report.RunReport(
			config.location,
			config.reportName,
			config.extension,
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Report failed: %s\n", err)
			os.Exit(1)
		}

		fmt.Print(report)
	}
}
