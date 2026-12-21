package main

import (
	"database/sql"
	"errors"
	"strings"
)

var errSuggestionConflict = errors.New("edition changed, duplicate listing or ambiguous brewery")

func breweryKey(s SuggestionInput) string {
	if !s.Brewery {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(Slugify(s.Name), "brasserie-"), "-brewery")
}

// Never guess between namesakes or silently merge records from different towns.
func lookupBrewery(tx *sql.Tx, s SuggestionInput) (int64, bool, error) {
	rows, err := tx.Query(`SELECT b.id,b.name,b.city,EXISTS(SELECT 1 FROM festivals_breweries fb WHERE fb.brewery_id=b.id AND fb.festival_id=$1) FROM breweries b`, s.FestivalID)
	if err != nil {
		return 0, false, err
	}
	defer rows.Close()
	var match int64
	var linked bool
	key := breweryKey(s)
	for rows.Next() {
		var id int64
		var name, city string
		var present bool
		if err := rows.Scan(&id, &name, &city, &present); err != nil {
			return 0, false, err
		}
		if breweryKey(SuggestionInput{Brewery: true, Name: name}) != key {
			continue
		}
		if match != 0 || (city != "" && Slugify(city) != Slugify(s.City)) {
			return 0, false, errSuggestionConflict
		}
		match, linked = id, present
	}
	return match, linked, rows.Err()
}

func eligible(tx *sql.Tx, s SuggestionInput) (bool, error) {
	var ok bool
	if s.Brewery {
		err := tx.QueryRow(`SELECT EXISTS(SELECT FROM festivals WHERE id=$1 AND start_date=$2 AND end_date=$3 AND end_date>=CURRENT_DATE)`, s.FestivalID, s.StartDate, s.EndDate).Scan(&ok)
		if err != nil || !ok {
			return false, err
		}
		_, linked, err := lookupBrewery(tx, s)
		if errors.Is(err, errSuggestionConflict) {
			return false, nil
		}
		return !linked, err
	}
	err := tx.QueryRow(`SELECT ($1::bigint IS NULL OR EXISTS(
 SELECT FROM festivals WHERE id=$1 AND end_date>=CURRENT_DATE AND extract(year FROM start_date)=extract(year FROM $2::date)
 AND (start_date<>$2 OR end_date<>$3::date)))
 AND NOT EXISTS(SELECT FROM festivals WHERE id IS DISTINCT FROM $1 AND start_date=$2
 AND lower(city)=lower($4) AND (lower(name)=lower($5) OR (website<>'' AND website=$6)))`, s.FestivalID, s.StartDate, s.EndDate, s.City, s.Name, s.Website).Scan(&ok)
	return ok, err
}

func approveAttendance(tx *sql.Tx, s SuggestionInput) error {
	id, _, err := lookupBrewery(tx, s)
	if err != nil {
		return err
	}
	if id == 0 {
		err = tx.QueryRow(`INSERT INTO breweries(name,description,city,website,logo) VALUES($1,$2,$3,$4,$5) RETURNING id`, s.Name, s.Description, s.City, s.Website, s.Image).Scan(&id)
		if err != nil {
			return err
		}
	}
	_, err = tx.Exec(`INSERT INTO festivals_breweries(festival_id,brewery_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, s.FestivalID, id)
	return err
}
