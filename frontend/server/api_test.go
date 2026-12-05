package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type apiStub struct {
	server *httptest.Server
	hits   atomic.Int32
	status atomic.Int32
	body   atomic.Value
}

func newAPIStub(t *testing.T, body string) *apiStub {
	t.Helper()
	stub := &apiStub{}
	stub.status.Store(http.StatusOK)
	stub.body.Store(body)
	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stub.hits.Add(1)
		w.WriteHeader(int(stub.status.Load()))
		w.Write([]byte(stub.body.Load().(string)))
	}))
	t.Cleanup(stub.server.Close)
	return stub
}

func newTestClient(stub *apiStub, clock *time.Time) *apiClient {
	client := newAPIClient(stub.server.URL, time.Minute)
	client.now = func() time.Time { return *clock }
	return client
}

const festivalsJSON = `[{"id":8,"name":"Brest Beer Fest","slug":"brest-beer-fest","startDate":"2027-05-01T00:00:00Z","endDate":"2027-05-03T00:00:00Z"}]`

func TestAPIClientDecodesFestivals(t *testing.T) {
	clock := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	client := newTestClient(newAPIStub(t, festivalsJSON), &clock)

	festivals, err := client.Festivals(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(festivals) != 1 || festivals[0].Slug != "brest-beer-fest" || !festivals[0].StartDate.Equal(day(2027, 5, 1)) {
		t.Errorf("unexpected festivals %+v", festivals)
	}
}

func TestAPIClientCachesUntilTheTTLExpires(t *testing.T) {
	clock := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	stub := newAPIStub(t, festivalsJSON)
	client := newTestClient(stub, &clock)

	for i := 0; i < 3; i++ {
		if _, err := client.Festivals(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if hits := stub.hits.Load(); hits != 1 {
		t.Errorf("expected 1 API call within the TTL, got %d", hits)
	}

	clock = clock.Add(2 * time.Minute)
	if _, err := client.Festivals(context.Background()); err != nil {
		t.Fatal(err)
	}
	if hits := stub.hits.Load(); hits != 2 {
		t.Errorf("expected a refresh after the TTL, got %d calls", hits)
	}
}

func TestAPIClientServesStaleDataWhenTheAPIFails(t *testing.T) {
	clock := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	stub := newAPIStub(t, festivalsJSON)
	client := newTestClient(stub, &clock)

	if _, err := client.Festivals(context.Background()); err != nil {
		t.Fatal(err)
	}

	stub.status.Store(http.StatusInternalServerError)
	clock = clock.Add(2 * time.Minute)

	festivals, err := client.Festivals(context.Background())
	if err != nil {
		t.Fatalf("expected stale data, got error %v", err)
	}
	if len(festivals) != 1 {
		t.Errorf("unexpected festivals %+v", festivals)
	}
}

func TestAPIClientReportsErrorsWithoutCache(t *testing.T) {
	clock := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	stub := newAPIStub(t, festivalsJSON)
	stub.status.Store(http.StatusBadGateway)
	client := newTestClient(stub, &clock)

	if _, err := client.Festivals(context.Background()); err == nil {
		t.Error("expected an error for a non-200 response")
	}
}

func TestAPIClientDoesNotCacheInvalidJSON(t *testing.T) {
	clock := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	stub := newAPIStub(t, "<html>oops</html>")
	client := newTestClient(stub, &clock)

	if _, err := client.Festivals(context.Background()); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}

	stub.body.Store(festivalsJSON)
	if _, err := client.Festivals(context.Background()); err != nil {
		t.Errorf("expected the next call to retry and succeed, got %v", err)
	}
}

func TestAPIClientRequestsFestivalBreweriesByID(t *testing.T) {
	clock := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	var requestedPath atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath.Store(r.URL.Path)
		w.Write([]byte(`[{"id":1,"name":"Brasserie du Ponant"}]`))
	}))
	t.Cleanup(server.Close)

	client := newAPIClient(server.URL, time.Minute)
	client.now = func() time.Time { return clock }

	breweries, err := client.FestivalBreweries(context.Background(), 8)
	if err != nil {
		t.Fatal(err)
	}
	if requestedPath.Load() != "/api/festivals/8/breweries" || len(breweries) != 1 {
		t.Errorf("unexpected request %v / breweries %+v", requestedPath.Load(), breweries)
	}
}
