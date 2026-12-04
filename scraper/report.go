package main

import (
	"fmt"
	"io"
)

func dates(start, end string) string {
	if start == end {
		return start
	}
	return start + " → " + end
}

func place(p Proposal) string {
	if p.Region == "" {
		return p.City
	}
	return p.City + " (" + p.Region + ")"
}

func printReport(w io.Writer, r Report) {
	fmt.Fprintf(w, "Rechecked %d known festivals, %d Claude runs, estimated usage $%.2f\n", r.Checked, r.Jobs, r.CostUSD)
	fmt.Fprintf(w, "\nNEW (%d)\n", len(r.New))
	for _, p := range r.New {
		fmt.Fprintf(w, "  %s  %s, %s  %.0f%%\n      %s\n", dates(p.StartDate, p.EndDate), p.Name, place(p), p.Confidence*100, p.SourceURL)
	}
	fmt.Fprintf(w, "\nUPDATES (%d)\n", len(r.Updates))
	for _, p := range r.Updates {
		fmt.Fprintf(w, "  #%d %s: %s ⇒ %s  %.0f%%\n      %s\n", *p.ExistingID, p.PreviousName,
			dates(p.PreviousStartDate, p.PreviousEndDate), dates(p.StartDate, p.EndDate), p.Confidence*100, p.SourceURL)
	}
	if len(r.Unchanged) > 0 {
		fmt.Fprintf(w, "\nUNCHANGED (%d)\n", len(r.Unchanged))
		for _, p := range r.Unchanged {
			fmt.Fprintf(w, "  #%d %s  %s\n", *p.ExistingID, p.PreviousName, dates(p.StartDate, p.EndDate))
		}
	}
	if len(r.StillStale) > 0 {
		fmt.Fprintf(w, "\nNO NEXT EDITION FOUND (%d)\n", len(r.StillStale))
		for _, s := range r.StillStale {
			fmt.Fprintf(w, "  #%d %s, last ended %s\n", s.ID, s.Name, s.EndDate)
		}
	}
	if len(r.Unchecked) > 0 {
		fmt.Fprintf(w, "\nNOT CHECKED, CLAUDE RUN FAILED (%d)\n", len(r.Unchecked))
		for _, s := range r.Unchecked {
			fmt.Fprintf(w, "  #%d %s\n", s.ID, s.Name)
		}
	}
	if len(r.Rejected) > 0 {
		fmt.Fprintf(w, "\nREJECTED (%d)\n", len(r.Rejected))
		for _, x := range r.Rejected {
			fmt.Fprintf(w, "  %s, %s %s: %v\n      %s\n", x.Name, x.City, x.StartDate, x.Reasons, x.SourceURL)
		}
	}
	if r.Submitted != nil {
		fmt.Fprintf(w, "\nSUBMITTED: %d new suggestions, %d already known\n", r.Submitted.Created, r.Submitted.Skipped)
	}
	if len(r.Errors) > 0 {
		fmt.Fprintf(w, "\nERRORS (%d)\n", len(r.Errors))
		for _, e := range r.Errors {
			fmt.Fprintf(w, "  %s\n", e)
		}
	}
}
