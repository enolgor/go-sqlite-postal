package server

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/enolgor/go-sqlite-radius/query"
	_ "modernc.org/sqlite"
)

var db *sql.DB

func Run(file string, port int) {
	var err error
	if db, err = sql.Open("sqlite", file); err != nil {
		log.Fatalf("Error opening db: %v", err)
	}
	defer db.Close()
	http.HandleFunc("/postal_codes", postalCodeHandler)
	http.Handle("/", http.FileServer(staticFS()))
	log.Printf("Running server on port %d\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
		log.Fatal(err)
	}
}

//go:embed static
var static embed.FS

func staticFS() http.FileSystem {
	fsys, err := fs.Sub(static, "static")
	if err != nil {
		log.Fatal(err)
	}
	return http.FS(fsys)
}

type Response struct {
	CenterLat     float64               `json:"center_lat"`
	CenterLon     float64               `json:"center_lon"`
	Data          []query.PostalCodeRow `json:"data"`
	ElapsedTimeMs int64                 `json:"elapsed_time_ms"`
}

func postalCodeHandler(w http.ResponseWriter, req *http.Request) {
	postalCode := req.URL.Query().Get("postcode")
	radiusStr := req.URL.Query().Get("radius")
	country := req.URL.Query().Get("country")
	allowedCountriesStr := req.URL.Query().Get("allowed_countries")
	if postalCode == "" || radiusStr == "" || country == "" {
		http.Error(w, "Missing required parameters", http.StatusBadRequest)
		return
	}
	radius, err := strconv.ParseFloat(radiusStr, 64)
	if err != nil {
		http.Error(w, "Invalid radius", http.StatusBadRequest)
		return
	}
	allowedCountries := strings.Split(allowedCountriesStr, ",")
	now := time.Now()
	lat, lon, err := query.ReadLatLon(db, postalCode, country)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error reading postal code: %v", err), http.StatusInternalServerError)
		return
	}
	postalCodes, err := query.NewRadiusQueryBuilder(lat, lon, radius).SetCountries(allowedCountries...).Query(db)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error querying postal codes: %v", err), http.StatusInternalServerError)
		return
	}
	elapsedTimeMs := time.Since(now).Milliseconds()
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.Encode(Response{CenterLat: lat, CenterLon: lon, Data: postalCodes, ElapsedTimeMs: elapsedTimeMs})
}
