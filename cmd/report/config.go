package main

type CommandLineOpts struct {
	server          string
	user            string
	password        string
	credentialsFile string
	verbose         bool
	location        string
	reportName      string
	extension       string
	lines           bool
}
