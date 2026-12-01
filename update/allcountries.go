package update

import (
	"archive/zip"
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

const all_countries_zipCodeURL = "https://download.geonames.org/export/zip/allCountries.zip"
const all_countries_postalcode_zip_file string = "./dump/allCountries.zip"
const all_countries_zip_file_target string = "allCountries.txt"
const all_countries_postalcode_file string = "./dump/allCountries.txt"

func updateAllCountries() error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if err := fetchAllCountries(); err != nil {
		return err
	}

	file, err := os.Open(all_countries_postalcode_file)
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
		if _, err := tx.Exec("INSERT OR REPLACE INTO postal_codes (country, postal_code, city, latitude, longitude) VALUES (?, ?, ?, ?, ?)", parts[0], parts[1], parts[2], parts[9], parts[10]); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

func fetchAllCountries() error {
	f, err := os.OpenFile(all_countries_postalcode_zip_file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.ModePerm)
	if err != nil {
		return err
	}
	defer f.Close()
	resp, err := http.Get(all_countries_zipCodeURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if _, err = io.Copy(f, resp.Body); err != nil {
		return err
	}
	return extract_all_countries_zip_postal_codes()
}

func extract_all_countries_zip_postal_codes() error {
	zipFile := all_countries_postalcode_zip_file
	targetFile := all_countries_zip_file_target
	outputFile := all_countries_postalcode_file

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
