package main

import "time"

type Existing struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
	City      string    `json:"city"`
	Region    string    `json:"region"`
	Website   string    `json:"website"`
}

type Candidate struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	City        string  `json:"city"`
	Website     string  `json:"website"`
	Image       string  `json:"image"`
	SourceURL   string  `json:"source_url"`
	Confidence  float64 `json:"confidence"`
	ExistingID  *int64  `json:"existing_id"`
}

type Place struct {
	City      string  `json:"city"`
	Region    string  `json:"region"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Proposal struct {
	Brewery           bool    `json:"brewery,omitempty"`
	ExistingID        *int64  `json:"existing_id,omitempty"`
	Name              string  `json:"name"`
	Description       string  `json:"description"`
	StartDate         string  `json:"start_date"`
	EndDate           string  `json:"end_date"`
	City              string  `json:"city"`
	Region            string  `json:"region"`
	Latitude          float64 `json:"latitude"`
	Longitude         float64 `json:"longitude"`
	Image             string  `json:"image"`
	Website           string  `json:"website"`
	SourceURL         string  `json:"source_url"`
	Confidence        float64 `json:"confidence"`
	PreviousName      string  `json:"previous_name,omitempty"`
	PreviousStartDate string  `json:"previous_start_date,omitempty"`
	PreviousEndDate   string  `json:"previous_end_date,omitempty"`
}

type Rejection struct {
	Name      string   `json:"name"`
	City      string   `json:"city"`
	StartDate string   `json:"start_date"`
	SourceURL string   `json:"source_url"`
	Reasons   []string `json:"reasons"`
}

type Stale struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	EndDate string `json:"end_date"`
}

type Report struct {
	Checked    int         `json:"checked"`
	Jobs       int         `json:"jobs"`
	Attempts   int         `json:"attempts"`
	Tokens     int         `json:"tokens"`
	Attendance []Proposal  `json:"attendance"`
	New        []Proposal  `json:"new"`
	Updates    []Proposal  `json:"updates"`
	Unchanged  []Proposal  `json:"unchanged"`
	Rejected   []Rejection `json:"rejected"`
	StillStale []Stale     `json:"still_stale"`
	Unchecked  []Stale     `json:"unchecked"`
	Errors     []string    `json:"errors"`
	Submitted  *Submitted  `json:"submitted,omitempty"`
}
