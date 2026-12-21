package main

import "fmt"

// Reuse the structured result format, binding every row to one requested edition.
func lineupPrompt(e Existing) string {
	return fmt.Sprintf(`Find the complete brewery lineup for exactly this edition:
%s
Use the organiser's dated exhibitor list and brewery announcements. Check the edition year on the roster itself. Ignore old lists, sponsors, suppliers, non-brewers and guesses.
In the festivals array return one item per confirmed attending brewery. Copy the festival id into existing_id and its exact start_date and end_date. Use the BREWERY's name, home city, short French description, official website and logo (empty strings for unknown optional fields). Cite the exact attendance evidence URL in source_url. Confidence is 0 to 1. Return [] in festivals if no confirmed lineup.`, knownLines([]Existing{e}))
}

func (p *Pipeline) lineup(r *Report, e Existing, rows []Candidate) {
	seen := map[string]bool{}
	for _, raw := range rows {
		c := clean(raw)
		if c.ExistingID == nil || *c.ExistingID != e.ID || c.StartDate != e.StartDate.Format(dateLayout) || c.EndDate != e.EndDate.Format(dateLayout) {
			r.Errors = append(r.Errors, fmt.Sprintf("lineup #%d: wrong edition for %s", e.ID, c.Name))
			continue
		}
		if reasons := validate(c, p.Limits); len(reasons) > 0 {
			r.Rejected = append(r.Rejected, Rejection{c.Name, c.City, c.StartDate, c.SourceURL, reasons})
			continue
		}
		key := normalize(c.Name)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		r.Attendance = append(r.Attendance, Proposal{Brewery: true, ExistingID: &e.ID, PreviousName: e.Name, Name: c.Name, Description: c.Description, City: c.City, StartDate: c.StartDate, EndDate: c.EndDate, SourceURL: c.SourceURL, Website: c.Website, Image: c.Image, Confidence: c.Confidence})
	}
}
