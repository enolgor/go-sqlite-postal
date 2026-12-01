package query

import (
	"database/sql"
	"log"
	"strings"

	_ "modernc.org/sqlite"
)

type PostalCodeRow struct {
	Country    string  `json:"country"`
	City       string  `json:"city"`
	PostalCode string  `json:"postal_code"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
}

func Run(postalCode string, radius float64, postalCodeCountry string, countriesCsv string, queryFile string) {
	db, err := sql.Open("sqlite", queryFile)
	if err != nil {
		log.Fatalf("Error opening db: %v", err)
	}
	defer db.Close()
	lat, lon, err := ReadLatLon(db, postalCode, postalCodeCountry)
	if err != nil {
		log.Fatalf("Error reading postal code: %v", err)
	}
	countries := strings.Split(countriesCsv, ",")
	if len(countries) == 0 || (len(countries) == 1 && countries[0] == "") {
		countries = []string{postalCodeCountry}
	}
	postalCodes, err := NewRadiusQueryBuilder(lat, lon, radius).SetCountries(countries...).Query(db)
	if err != nil {
		log.Fatalf("Error querying postal codes: %v", err)
	}
	for _, row := range postalCodes {
		log.Printf("%s,%s,%f,%f\n", row.Country, row.PostalCode, row.Latitude, row.Longitude)
	}
}

func ReadLatLon(db *sql.DB, postalCode string, country string) (float64, float64, error) {
	var lat, lon float64
	err := db.QueryRow("SELECT latitude, longitude FROM postal_codes WHERE country = ? AND postal_code = ?", country, postalCode).Scan(&lat, &lon)
	return lat, lon, err
}
