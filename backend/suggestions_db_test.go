package main

import (
	"errors"
	"os"
	"testing"
)

func testDatabase(t *testing.T) *Database {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := NewDatabase(url, "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.db.Exec(`TRUNCATE breweries, festival_suggestions, festivals_breweries, festivals RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}
	if err := db.migrate(); err != nil {
		t.Fatalf("migration must be repeatable: %v", err)
	}
	return db
}

func input(festivalID *int64, name, start, end string) SuggestionInput {
	return SuggestionInput{
		FestivalID: festivalID, Name: name, Description: "Festival", StartDate: start, EndDate: end,
		City: "Brest", Region: "Bretagne", Latitude: 48.4, Longitude: -4.49,
		Image: "https://img/x.jpg", Website: "https://brest.fr", SourceURL: "https://brest.fr/2027", Confidence: 0.9,
	}
}

type seeded struct {
	db       *Database
	festival int64
	newID    int64
	updateID int64
	otherID  int64
}

func pendingByKind(t *testing.T, db *Database) (newOne, update, other Suggestion) {
	pending, err := db.GetSuggestions(StatusPending)
	if err != nil || len(pending) != 3 {
		t.Fatalf("pending: %v %+v", err, pending)
	}
	for _, s := range pending {
		switch {
		case s.FestivalID == nil:
			newOne = s
		case s.StartDate == "2097-09-11":
			update = s
		default:
			other = s
		}
	}
	return newOne, update, other
}

func seedSuggestions(t *testing.T) seeded {
	db := testDatabase(t)
	festival, err := db.CreateFestival(&FestivalDB{Name: "Chalon Festi Bière", StartDate: "2097-09-08", EndDate: "2097-09-09", City: "Chalon-sur-Saône", Website: "https://chalon"})
	if err != nil {
		t.Fatal(err)
	}
	id := festival.ID
	missing := int64(9999)
	result, err := db.CreateSuggestions([]SuggestionInput{
		input(nil, "Brest Bière Fest", "2097-05-08", "2097-05-09"),
		input(nil, "BREST BIÈRE FEST", "2097-05-08", "2097-05-09"),
		input(&id, "Chalon Festi Bière 2027", "2097-09-11", "2097-09-12"),
		input(&id, "Chalon Festi Bière", "2097-09-11", "2097-09-12"),
		input(&id, "Chalon Festi Bière", "2097-09-18", "2097-09-19"),
		input(&id, "Chalon unchanged", "2097-09-08", "2097-09-09"),
		input(&missing, "Ghost", "2097-01-01", "2097-01-02"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created != 3 || result.Skipped != 4 {
		t.Fatalf("expected 3 created and 4 skipped, got %+v", result)
	}
	newOne, update, other := pendingByKind(t, db)
	return seeded{db: db, festival: id, newID: newOne.ID, updateID: update.ID, otherID: other.ID}
}

func TestPendingSuggestionsCarryTheCurrentFestival(t *testing.T) {
	db := seedSuggestions(t).db
	newOne, update, _ := pendingByKind(t, db)
	if newOne.Current != nil {
		t.Fatal("new festival suggestions have no current festival")
	}
	if update.Current == nil || update.Current.StartDate != "2097-09-08" || update.Current.Name != "Chalon Festi Bière" {
		t.Fatalf("update must carry the current festival: %+v", update.Current)
	}
}

func TestApprovingAnUpdateSetsDatesAndClosesOtherPending(t *testing.T) {
	seed := seedSuggestions(t)
	approved, err := seed.db.ReviewSuggestion(seed.updateID, true)
	if err != nil || approved.Status != StatusApproved {
		t.Fatalf("approve update: %v %+v", err, approved)
	}
	festivals, _ := seed.db.GetFestivals()
	if len(festivals) != 1 {
		t.Fatalf("expected one festival, got %+v", festivals)
	}
	f := festivals[0]
	if f.StartDate.Format(DefaultTimeFormat) != "2097-09-11" || f.Region != "Bretagne" || f.Website != "https://chalon" || f.Image != "https://img/x.jpg" {
		t.Fatalf("update must set dates and fill only blank fields: %+v", f)
	}
	if _, err := seed.db.ReviewSuggestion(seed.otherID, true); !errors.Is(err, ErrSuggestionReviewed) {
		t.Fatalf("other pending updates for the festival must be closed: %v", err)
	}
	if _, err := seed.db.ReviewSuggestion(seed.updateID, false); !errors.Is(err, ErrSuggestionReviewed) {
		t.Fatalf("expected already reviewed, got %v", err)
	}
	if _, err := seed.db.ReviewSuggestion(123456, true); !errors.Is(err, ErrSuggestionNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestRejectedSuggestionsNeverComeBack(t *testing.T) {
	seed := seedSuggestions(t)
	if _, err := seed.db.ReviewSuggestion(seed.newID, false); err != nil {
		t.Fatal(err)
	}
	again, err := seed.db.CreateSuggestions([]SuggestionInput{input(nil, "Brest Bière Fest", "2097-05-08", "2097-05-09")})
	if err != nil || again.Created != 0 {
		t.Fatalf("a rejected suggestion must not come back: %v %+v", err, again)
	}
	rejected, _ := seed.db.GetSuggestions(StatusRejected)
	if len(rejected) != 1 {
		t.Fatalf("expected 1 rejected, got %+v", rejected)
	}
}

func TestApprovingANewSuggestionCreatesTheFestival(t *testing.T) {
	seed := seedSuggestions(t)
	if _, err := seed.db.ReviewSuggestion(seed.newID, true); err != nil {
		t.Fatal(err)
	}
	festivals, _ := seed.db.GetFestivals()
	if len(festivals) != 2 || festivals[0].Name != "Brest Bière Fest" || festivals[0].Location.Latitude != 48.4 {
		t.Fatalf("approving a new suggestion must create the festival: %+v", festivals)
	}
}

func seedAttendance(t *testing.T) *Database {
	t.Helper()
	db := testDatabase(t)
	f, err := db.CreateFestival(&FestivalDB{Name: "Expo", StartDate: "2097-03-19", EndDate: "2097-03-21", City: "Saint-Malo"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.db.Exec("INSERT INTO breweries(name,city) VALUES ('Brasserie Écume','Brest')")
	if err != nil {
		t.Fatal(err)
	}
	a := input(&f.ID, "Ecume", "2097-03-19", "2097-03-21")
	a.Brewery = true
	a.Latitude, a.Longitude = 0, 0
	if err := validateSuggestion(&a); err != nil {
		t.Fatal(err)
	}
	b := a
	b.Name = "Mousse"
	c := a
	c.Name = "Stale"
	batch := []SuggestionInput{a, a, b, c, input(&f.ID, "Expo", "2098-03-19", "2098-03-21")}
	result, err := db.CreateSuggestions(batch)
	if err != nil || result.Created != 3 {
		t.Fatal(result, err)
	}
	return db
}

func TestSuggestionAttendance(t *testing.T) {
	db := seedAttendance(t)
	rows, err := db.GetSuggestions(StatusPending)
	if err != nil || len(rows) != 3 {
		t.Fatal(rows, err)
	}
	var stale int64
	for _, s := range rows {
		if !s.Brewery {
			t.Fatal(s)
		}
		if s.Name == "Stale" {
			stale = s.ID
			continue
		}
		if _, err := db.ReviewSuggestion(s.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	var links, count int
	if err := db.db.QueryRow("SELECT count(*),(SELECT count(*) FROM breweries) FROM festivals_breweries").Scan(&links, &count); err != nil || links != 2 || count != 2 {
		t.Fatal(links, count, err)
	}
	if _, err = db.db.Exec("UPDATE festivals SET end_date='2097-03-22'"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ReviewSuggestion(stale, true); !errors.Is(err, errSuggestionConflict) {
		t.Fatal(err)
	}
}
