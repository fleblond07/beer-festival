package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testScraperToken = "0123456789abcdef0123456789abcdef"

func validSuggestionJSON(overrides string) string {
	base := `"name":"Brest Bière Fest","description":"Festival","start_date":"2027-05-08","end_date":"2027-05-09",` +
		`"city":"Brest","region":"Bretagne","latitude":48.4,"longitude":-4.49,"image":"","website":"https://brest.fr",` +
		`"source_url":"https://brest.fr/2027","confidence":0.9,"festival_id":null`
	if overrides != "" {
		base += "," + overrides
	}
	return `{"suggestions":[{` + base + `}]}`
}

func adminDB() *MockDatabase {
	return &MockDatabase{verifyTokenFunc: func(token string) (*User, error) {
		if token == "admin-token" {
			return &User{ID: "1", Email: "admin@example.com"}, nil
		}
		return nil, errors.New("invalid")
	}}
}

func TestPostSuggestionsRequiresScraperToken(t *testing.T) {
	db := adminDB()
	called := false
	db.createSuggestionsFunc = func(s []SuggestionInput) (*SuggestionBatchResult, error) {
		called = true
		return &SuggestionBatchResult{Created: len(s)}, nil
	}
	cases := []struct {
		name, configured, header string
	}{
		{"no header", testScraperToken, ""},
		{"wrong token", testScraperToken, "Bearer " + strings.Repeat("x", 32)},
		{"admin JWT is not enough", testScraperToken, "Bearer admin-token"},
		{"disabled when token too short", "short", "Bearer short"},
		{"disabled when token unset", "", "Bearer "},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodPost, SuggestionsPath, strings.NewReader(validSuggestionJSON("")))
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		w := httptest.NewRecorder()
		makeSuggestionsHandler(db, "*", tc.configured)(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: expected 401, got %d", tc.name, w.Code)
		}
	}
	if called {
		t.Fatal("database must not be called without the scraper token")
	}
}

func TestPostSuggestionsValidatesAndCreates(t *testing.T) {
	var received []SuggestionInput
	db := &MockDatabase{createSuggestionsFunc: func(s []SuggestionInput) (*SuggestionBatchResult, error) {
		received = s
		return &SuggestionBatchResult{Created: 1}, nil
	}}
	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, SuggestionsPath, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+testScraperToken)
		w := httptest.NewRecorder()
		makeSuggestionsHandler(db, "*", testScraperToken)(w, req)
		return w
	}
	w := post(validSuggestionJSON(`"name":"  Brest Bière Fest  "`))
	if w.Code != http.StatusOK || len(received) != 1 || received[0].Name != "Brest Bière Fest" {
		t.Fatalf("expected creation, got %d %s %+v", w.Code, w.Body.String(), received)
	}
	var result SuggestionBatchResult
	json.Unmarshal(w.Body.Bytes(), &result)
	if result.Created != 1 {
		t.Fatalf("unexpected result %+v", result)
	}
	received = nil
	bad := map[string]string{
		"missing name":       `"name":""`,
		"bad date":           `"start_date":"May 2027"`,
		"ends before start":  `"end_date":"2027-05-01"`,
		"too long":           `"end_date":"2027-05-18"`,
		"script source":      `"source_url":"javascript:alert(1)"`,
		"bad image":          `"image":"data:image/png;base64,x"`,
		"outside France":     `"latitude":40.4,"longitude":-3.7`,
		"confidence above 1": `"confidence":1.5`,
		"bad festival id":    `"festival_id":-1`,
		"unknown field":      `"status":"approved"`,
	}
	for name, override := range bad {
		if w := post(validSuggestionJSON(override)); w.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", name, w.Code)
		}
	}
	if w := post(validSuggestionJSON("") + `{"suggestions":[]}`); w.Code != http.StatusBadRequest {
		t.Errorf("trailing data: expected 400, got %d", w.Code)
	}
	if w := post(`{"suggestions":[` + strings.Repeat(`{},`, MaxSuggestionsPerPost) + `{}]}`); w.Code != http.StatusBadRequest {
		t.Errorf("too many suggestions: expected 400, got %d", w.Code)
	}
	if received != nil {
		t.Fatal("invalid batches must not reach the database")
	}
}

func TestGetSuggestionsRequiresAdmin(t *testing.T) {
	db := adminDB()
	var asked string
	db.getSuggestionsFunc = func(status string) ([]Suggestion, error) {
		asked = status
		return []Suggestion{{ID: 7, SuggestionInput: SuggestionInput{Name: "Brest Bière Fest"}}}, nil
	}
	get := func(query, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, SuggestionsPath+query, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		makeSuggestionsHandler(db, "*", testScraperToken)(w, req)
		return w
	}
	if w := get("", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
	if w := get("", testScraperToken); w.Code != http.StatusUnauthorized {
		t.Fatalf("scraper token must not read the queue, got %d", w.Code)
	}
	w := get("", "admin-token")
	if w.Code != http.StatusOK || asked != StatusPending || !strings.Contains(w.Body.String(), "Brest") {
		t.Fatalf("got %d %s (%s)", w.Code, w.Body.String(), asked)
	}
	if get("?status=rejected", "admin-token"); asked != StatusRejected {
		t.Fatalf("status filter ignored: %s", asked)
	}
	if w := get("?status=all", "admin-token"); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestReviewSuggestion(t *testing.T) {
	db := adminDB()
	var calls []string
	db.reviewSuggestionFunc = func(id int64, approve bool) (*Suggestion, error) {
		switch id {
		case 404:
			return nil, ErrSuggestionNotFound
		case 409:
			return nil, ErrSuggestionReviewed
		}
		calls = append(calls, map[bool]string{true: "approve", false: "reject"}[approve])
		return &Suggestion{ID: id, Status: StatusApproved}, nil
	}
	review := func(path, token string) int {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		makeReviewSuggestionHandler(db, "*")(w, req)
		return w.Code
	}
	if code := review("/api/suggestions/7/approve", ""); code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", code)
	}
	if code := review("/api/suggestions/7/approve", testScraperToken); code != http.StatusUnauthorized {
		t.Fatalf("scraper token must not approve, got %d", code)
	}
	for path, want := range map[string]int{
		"/api/suggestions/7/approve":   http.StatusOK,
		"/api/suggestions/8/reject":    http.StatusOK,
		"/api/suggestions/404/approve": http.StatusNotFound,
		"/api/suggestions/409/reject":  http.StatusConflict,
		"/api/suggestions/7/publish":   http.StatusNotFound,
		"/api/suggestions/abc/approve": http.StatusNotFound,
		"/api/suggestions/-1/approve":  http.StatusNotFound,
	} {
		if code := review(path, "admin-token"); code != want {
			t.Errorf("%s: expected %d, got %d", path, want, code)
		}
	}
	if strings.Join(calls, ",") != "approve,reject" && strings.Join(calls, ",") != "reject,approve" {
		t.Fatalf("unexpected calls %v", calls)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/suggestions/7/approve", nil)
	w := httptest.NewRecorder()
	makeReviewSuggestionHandler(db, "*")(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", w.Code)
	}
}
