package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/enolgor/go-sqlite-radius/query"
	"github.com/enolgor/go-sqlite-radius/server"
	"github.com/enolgor/go-sqlite-radius/update"
)

func main() {
	updateCmd := flag.NewFlagSet("update", flag.ExitOnError)
	updateCountries := updateCmd.String("countries", "", "Comma separated ISO2 country codes to update")
	updateReset := updateCmd.Bool("reset", false, "Reset all data before updating")
	updateFile := updateCmd.String("file", "postal.db", "Path to the sqlite file")

	queryCmd := flag.NewFlagSet("query", flag.ExitOnError)
	queryPostalCode := queryCmd.String("postcode", "", "Postal code to query")
	queryPostalCodeCountry := queryCmd.String("country", "", "ISO2 country code of the postal code to query")
	queryRadius := queryCmd.Float64("radius", 0, "Radius in km to search within")
	queryCountries := queryCmd.String("countries", "", "Comma separated ISO2 country codes to search within")
	queryFile := queryCmd.String("file", "postal.db", "Path to the sqlite file")

	serverCmd := flag.NewFlagSet("server", flag.ExitOnError)
	serverFile := serverCmd.String("file", "postal.db", "Path to the sqlite file")
	serverPort := serverCmd.Int("port", 8080, "Port to run the server on")

	if len(os.Args) < 2 {
		fmt.Println("expected 'update' or 'query' subcommands")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "update":
		updateCmd.Parse(os.Args[2:])
		update.Run(*updateCountries, *updateReset, *updateFile)
	case "query":
		queryCmd.Parse(os.Args[2:])
		query.Run(*queryPostalCode, *queryRadius, *queryPostalCodeCountry, *queryCountries, *queryFile)
	case "server":
		serverCmd.Parse(os.Args[2:])
		server.Run(*serverFile, *serverPort)
	default:
		fmt.Println("expected 'update' or 'query' subcommands")
		os.Exit(1)
	}
}
