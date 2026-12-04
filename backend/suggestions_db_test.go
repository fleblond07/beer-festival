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
	if _, err := db.db.Exec(`TRUNCATE festival_suggestions, festivals_breweries, festivals RESTART IDENTITY CASCADE`); err != nil {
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

func TestSuggestionsAgainstPostgres(t *testing.T) {
	db := testDatabase(t)
	festival, err := db.CreateFestival(&FestivalDB{Name: "Chalon Festi Bière", StartDate: "2025-09-08", EndDate: "2025-09-09", City: "Chalon-sur-Saône", Website: "https://chalon"})
	if err != nil {
		t.Fatal(err)
	}
	id := festival.ID
	missing := int64(9999)

	result, err := db.CreateSuggestions([]SuggestionInput{
		input(nil, "Brest Bière Fest", "2027-05-08", "2027-05-09"),
		input(nil, "BREST BIÈRE FEST", "2027-05-08", "2027-05-09"),
		input(&id, "Chalon Festi Bière 2027", "2027-09-11", "2027-09-12"),
		input(&id, "Chalon Festi Bière", "2027-09-11", "2027-09-12"),
		input(&id, "Chalon Festi Bière", "2027-09-18", "2027-09-19"),
		input(&id, "Chalon unchanged", "2025-09-08", "2025-09-09"),
		input(&missing, "Ghost", "2027-01-01", "2027-01-02"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created != 3 || result.Skipped != 4 {
		t.Fatalf("expected 3 created and 4 skipped, got %+v", result)
	}

	pending, err := db.GetSuggestions(StatusPending)
	if err != nil || len(pending) != 3 {
		t.Fatalf("pending: %v %+v", err, pending)
	}
	var newID, updateID, otherUpdateID int64
	for _, s := range pending {
		switch {
		case s.FestivalID == nil:
			newID = s.ID
			if s.Current != nil {
				t.Fatal("new festival suggestions have no current festival")
			}
		case s.StartDate == "2027-09-11":
			updateID = s.ID
			if s.Current == nil || s.Current.StartDate != "2025-09-08" || s.Current.Name != "Chalon Festi Bière" {
				t.Fatalf("update must carry the current festival: %+v", s.Current)
			}
		default:
			otherUpdateID = s.ID
		}
	}

	approved, err := db.ReviewSuggestion(updateID, true)
	if err != nil || approved.Status != StatusApproved {
		t.Fatalf("approve update: %v %+v", err, approved)
	}
	festivals, _ := db.GetFestivals()
	if len(festivals) != 1 || festivals[0].StartDate.Format(DefaultTimeFormat) != "2027-09-11" ||
		festivals[0].Region != "Bretagne" || festivals[0].Website != "https://chalon" || festivals[0].Image != "https://img/x.jpg" {
		t.Fatalf("update must set dates and fill only blank fields: %+v", festivals)
	}
	if _, err := db.ReviewSuggestion(otherUpdateID, true); !errors.Is(err, ErrSuggestionReviewed) {
		t.Fatalf("other pending updates for the festival must be closed: %v", err)
	}
	if _, err := db.ReviewSuggestion(updateID, false); !errors.Is(err, ErrSuggestionReviewed) {
		t.Fatalf("expected already reviewed, got %v", err)
	}
	if _, err := db.ReviewSuggestion(123456, true); !errors.Is(err, ErrSuggestionNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}

	if _, err := db.ReviewSuggestion(newID, false); err != nil {
		t.Fatal(err)
	}
	again, err := db.CreateSuggestions([]SuggestionInput{input(nil, "Brest Bière Fest", "2027-05-08", "2027-05-09")})
	if err != nil || again.Created != 0 {
		t.Fatalf("a rejected suggestion must not come back: %v %+v", err, again)
	}
	rejected, _ := db.GetSuggestions(StatusRejected)
	if len(rejected) != 2 {
		t.Fatalf("expected 2 rejected, got %+v", rejected)
	}

	created, _ := db.CreateSuggestions([]SuggestionInput{input(nil, "Lille Beer Fest", "2027-03-01", "2027-03-02")})
	if created.Created != 1 {
		t.Fatal("expected a new suggestion")
	}
	pending, _ = db.GetSuggestions(StatusPending)
	if _, err := db.ReviewSuggestion(pending[0].ID, true); err != nil {
		t.Fatal(err)
	}
	festivals, _ = db.GetFestivals()
	if len(festivals) != 2 || festivals[0].Name != "Lille Beer Fest" || festivals[0].Location.Latitude != 48.4 {
		t.Fatalf("approving a new suggestion must create the festival: %+v", festivals)
	}
}
