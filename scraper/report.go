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

func printProposals(w io.Writer, title string, list []Proposal, always bool, line func(Proposal) string) {
	if len(list) == 0 && !always {
		return
	}
	fmt.Fprintf(w, "\n%s (%d)\n", title, len(list))
	for _, p := range list {
		fmt.Fprintln(w, line(p))
	}
}

func printStale(w io.Writer, title string, list []Stale, line func(Stale) string) {
	if len(list) == 0 {
		return
	}
	fmt.Fprintf(w, "\n%s (%d)\n", title, len(list))
	for _, s := range list {
		fmt.Fprintln(w, line(s))
	}
}

func printReport(w io.Writer, r Report) {
	fmt.Fprintf(w, "Rechecked %d known festivals, %d Codex attempts, %d tokens\n", r.Checked, r.Attempts, r.Tokens)
	printProposals(w, "NEW", r.New, true, func(p Proposal) string {
		return fmt.Sprintf("  %s  %s, %s  %.0f%%\n      %s", dates(p.StartDate, p.EndDate), p.Name, place(p), p.Confidence*100, p.SourceURL)
	})
	printProposals(w, "UPDATES", r.Updates, true, func(p Proposal) string {
		return fmt.Sprintf("  #%d %s: %s ⇒ %s  %.0f%%\n      %s", *p.ExistingID, p.PreviousName,
			dates(p.PreviousStartDate, p.PreviousEndDate), dates(p.StartDate, p.EndDate), p.Confidence*100, p.SourceURL)
	})
	printProposals(w, "UNCHANGED", r.Unchanged, false, func(p Proposal) string {
		return fmt.Sprintf("  #%d %s  %s", *p.ExistingID, p.PreviousName, dates(p.StartDate, p.EndDate))
	})
	printStale(w, "NO NEXT EDITION FOUND", r.StillStale, func(s Stale) string {
		return fmt.Sprintf("  #%d %s, last ended %s", s.ID, s.Name, s.EndDate)
	})
	printStale(w, "NOT CHECKED, CODEX RUN FAILED", r.Unchecked, func(s Stale) string {
		return fmt.Sprintf("  #%d %s", s.ID, s.Name)
	})
	printProposals(w, "BREWERY ATTENDANCE", r.Attendance, false, func(p Proposal) string {
		return fmt.Sprintf("  #%d %s: %s (%s) %s", *p.ExistingID, p.PreviousName, p.Name, p.City, p.SourceURL)
	})
	printRejected(w, r.Rejected)
	if r.Submitted != nil {
		fmt.Fprintf(w, "\nSUBMITTED: %d new suggestions, %d already known\n", r.Submitted.Created, r.Submitted.Skipped)
	}
	printErrors(w, r.Errors)
}

func printRejected(w io.Writer, rejected []Rejection) {
	if len(rejected) == 0 {
		return
	}
	fmt.Fprintf(w, "\nREJECTED (%d)\n", len(rejected))
	for _, x := range rejected {
		fmt.Fprintf(w, "  %s, %s %s: %v\n      %s\n", x.Name, x.City, x.StartDate, x.Reasons, x.SourceURL)
	}
}

func printErrors(w io.Writer, errors []string) {
	if len(errors) == 0 {
		return
	}
	fmt.Fprintf(w, "\nERRORS (%d)\n", len(errors))
	for _, e := range errors {
		fmt.Fprintf(w, "  %s\n", e)
	}
}
