package query

import (
	"database/sql"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/enolgor/go-sqlite-radius/coords"
)

type RadiusQueryBuilder struct {
	lat       float64
	lon       float64
	radius    float64
	countries []string
}

func NewRadiusQueryBuilder(lat, lon, radius float64) *RadiusQueryBuilder {
	return &RadiusQueryBuilder{
		lat,
		lon,
		radius,
		[]string{},
	}
}

func (qb *RadiusQueryBuilder) SetCountries(countries ...string) *RadiusQueryBuilder {
	for _, country := range countries {
		if strings.TrimSpace(country) != "" {
			qb.countries = append(qb.countries, country)
		}
	}
	return qb
}

func (qb *RadiusQueryBuilder) build() (string, []any, error) {
	bbox := coords.BoundingBoxAround(qb.lat, qb.lon, qb.radius+1)

	query := sq.Select("country", "postal_code", "city", "latitude", "longitude").From("postal_codes")
	query = query.Where(sq.And{
		sq.GtOrEq{"latitude": bbox.MinLat},
		sq.LtOrEq{"latitude": bbox.MaxLat},
	})
	if bbox.MinLon < bbox.MaxLon {
		query = query.Where(sq.And{
			sq.GtOrEq{"longitude": bbox.MinLon},
			sq.LtOrEq{"longitude": bbox.MaxLon},
		})
	} else {
		// Longitude wrapped around 180/-180
		query = query.Where(sq.Or{
			sq.GtOrEq{"longitude": bbox.MinLon},
			sq.LtOrEq{"longitude": bbox.MaxLon},
		})
	}
	if len(qb.countries) > 0 {
		query = query.Where(sq.Eq{"country": qb.countries})
	}
	return query.ToSql()
}

func (qb *RadiusQueryBuilder) Query(db *sql.DB) ([]PostalCodeRow, error) {
	sql, args, err := qb.build()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	filter := coords.RadiusFilter(qb.lat, qb.lon, qb.radius)
	results := []PostalCodeRow{}
	for rows.Next() {
		var row PostalCodeRow
		if err := rows.Scan(&row.Country, &row.PostalCode, &row.City, &row.Latitude, &row.Longitude); err != nil {
			return nil, err
		}
		if filter(row.Latitude, row.Longitude) {
			results = append(results, row)
		}
	}
	return results, nil
}
