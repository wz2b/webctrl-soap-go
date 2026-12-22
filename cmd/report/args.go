package main

import (
	"flag"
	"fmt"
	"os"
)

func processArgs() (config CommandLineOpts, err error) {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)

	fs.StringVar(&config.credentialsFile, "creds", "", "WebCTRL credentials file (user:password)")
	fs.StringVar(&config.user, "user", "", "WebCTRL username")
	fs.StringVar(&config.password, "password", "", "WebCTRL password")
	fs.StringVar(&config.server, "server", "", "URL to WebCTRL server")
	fs.StringVar(&config.location, "location", "", "GQL location")
	fs.StringVar(&config.reportName, "report", "", "WebCTRL report name")
	fs.StringVar(&config.extension, "extension", "csv", "Report output format")
	fs.BoolVar(&config.lines, "lines", false, "Use RunReportCSVLines instead of RunReport")
	fs.BoolVar(&config.verbose, "v", false, "Display extra information")

	if err = fs.Parse(os.Args[1:]); err != nil {
		return config, err
	}

	if config.server == "" {
		return config, fmt.Errorf("must specify a server")
	}

	if config.credentialsFile != "" {
		user, password, err := loadCredentialsFromFile(config.credentialsFile)
		if err != nil {
			return config, err
		}

		if config.user == "" {
			config.user = user
		}

		if config.password == "" {
			config.password = password
		}
	}

	if config.user == "" {
		return config, fmt.Errorf("username is required")
	}

	if config.password == "" {
		return config, fmt.Errorf("password is required")
	}

	if config.reportName == "" {
		return config, fmt.Errorf("must specify a report name")
	}

	switch fs.NArg() {
	case 0:
		if config.location == "" {
			config.location = "/trees/geographic"
		}
	case 1:
		if config.location != "" {
			return config, fmt.Errorf("location specified twice")
		}
		config.location = fs.Arg(0)
	default:
		return config, fmt.Errorf("too many positional arguments")
	}

	return config, nil
}
