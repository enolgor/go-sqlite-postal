package update

import (
	"archive/zip"
	"bufio"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func Run(updateCountries string, updateReset bool, updateFile string) {
	if updateReset {
		reset(updateFile)
	}
	setup(updateFile)
	countries := strings.Split(updateCountries, ",")
	if len(countries) == 0 || (len(countries) == 1 && countries[0] == "") {
		if err := updateAllCountries(); err != nil {
			cleanup()
			log.Fatalf("Error updating all countries: %v", err)
		}
	} else {
		for _, country := range countries {
			if err := updateCountry(country); err != nil {
				cleanup()
				log.Fatalf("Error updating country %s: %v", country, err)
			}
		}
	}

	cleanup()
}

func setup(updateFile string) {
	var err error
	if err = os.MkdirAll(dump_folder, os.ModePerm); err != nil {
		log.Fatalf("Error setting up: %v", err)
	}
	if db, err = sql.Open("sqlite", updateFile); err != nil {
		log.Fatalf("Error setting up: %v", err)
	}
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS postal_codes (country TEXT NOT NULL, postal_code TEXT NOT NULL, city TEXT NOT NULL, latitude REAL NOT NULL, longitude REAL NOT NULL)"); err != nil {
		log.Fatalf("Error setting up: %v", err)
	}
	if _, err := db.Exec("CREATE UNIQUE INDEX country_postal_code ON postal_codes(country, postal_code)"); err != nil {
		log.Fatalf("Error setting up: %v", err)
	}
}

func cleanup() {
	if db != nil {
		db.Close()
	}
	if err := os.RemoveAll(dump_folder); err != nil {
		log.Fatalf("Error cleaning up: %v", err)
	}
}

func reset(updateFile string) {
	if err := os.Remove(updateFile); err != nil {
		log.Fatalf("Error reseting db: %v", err)
	}
}

const zipCodeURL = "https://download.geonames.org/export/zip/%s.zip"
const dump_folder string = "./dump"
const postalcode_zip_file_pattern string = "./dump/%s.zip"
const postalcode_zip_file_target_pattern string = "%s.txt"
const postalcode_file_pattern string = "./dump/%s.txt"

func updateCountry(country string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM postal_codes WHERE country = ?", country); err != nil {
		return err
	}
	if err := fetchCountryData(country); err != nil {
		return err
	}

	file, err := os.Open(fmt.Sprintf(postalcode_file_pattern, country))
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var comment byte = '#'
	var line string
	var parts []string

	for scanner.Scan() {
		line = scanner.Text()
		if line[0] == comment {
			continue
		}
		parts = strings.Split(line, "	")
		if _, err := tx.Exec("INSERT OR REPLACE INTO postal_codes (country, postal_code, city, latitude, longitude) VALUES (?, ?, ?, ?, ?)", country, parts[1], parts[2], parts[9], parts[10]); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

func fetchCountryData(country string) error {
	f, err := os.OpenFile(fmt.Sprintf(postalcode_zip_file_pattern, country), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.ModePerm)
	if err != nil {
		return err
	}
	defer f.Close()
	resp, err := http.Get(fmt.Sprintf(zipCodeURL, country))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if _, err = io.Copy(f, resp.Body); err != nil {
		return err
	}
	return extract_zip_postal_code(country)
}

func extract_zip_postal_code(country string) error {
	zipFile := fmt.Sprintf(postalcode_zip_file_pattern, country)
	targetFile := fmt.Sprintf(postalcode_zip_file_target_pattern, country)
	outputFile := fmt.Sprintf(postalcode_file_pattern, country)

	reader, err := zip.OpenReader(zipFile)
	if err != nil {
		return err
	}
	defer reader.Close()

	for _, file := range reader.File {
		if file.Name == targetFile {
			rc, err := file.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			outFile, err := os.OpenFile(outputFile, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.ModePerm)
			if err != nil {
				return err
			}
			defer outFile.Close()
			_, err = io.Copy(outFile, rc)
			if err != nil {
				return err
			}
			return nil
		}
	}
	return fmt.Errorf("file %s not found in %s", targetFile, zipFile)
}
