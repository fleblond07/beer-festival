package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"
)

type Pipeline struct {
	Runner                       Runner
	Geocoder                     *Geocoder
	Limits                       Limits
	BatchSize                    int
	MaxCalls, MaxTokens, Retries int
	Lineups                      bool
	JobTimeout                   time.Duration
	RecheckAll                   bool
}

type job struct {
	name    string
	prompt  string
	ids     []int64
	edition *Existing
}

func (p *Pipeline) jobs(existing []Existing) ([]job, int) {
	today := p.Limits.Today.Format(dateLayout)
	horizon := p.Limits.Horizon.Format(dateLayout)
	var due []Existing
	for _, e := range existing {
		if p.RecheckAll || dueForRecheck(e, existing, p.Limits.Today) {
			due = append(due, e)
		}
	}
	size := max(p.BatchSize, 1)
	total := (len(due) + size - 1) / size
	var jobs []job
	for i := 0; i < len(due); i += size {
		batch := due[i:min(i+size, len(due))]
		ids := make([]int64, len(batch))
		for k, e := range batch {
			ids[k] = e.ID
		}
		jobs = append(jobs, job{name: fmt.Sprintf("recheck %d/%d", i/size+1, total), prompt: recheckPrompt(today, horizon, batch), ids: ids})
	}
	for i, regions := range regionGroups {
		jobs = append(jobs, job{name: fmt.Sprintf("discover %d/%d", i+1, len(regionGroups)), prompt: discoverPrompt(today, horizon, regions, existing)})
	}
	if p.Lineups {
		for i := range existing {
			e := &existing[i]
			if !e.EndDate.Before(p.Limits.Today) && e.StartDate.Before(p.Limits.Horizon) {
				jobs = append(jobs, job{name: fmt.Sprintf("lineup #%d", e.ID), edition: e, prompt: lineupPrompt(*e)})
			}
		}
	}
	return jobs, len(due)
}

// Keep jobs sequential so usage from one turn gates the next, including retries.
func (p *Pipeline) research(ctx context.Context, j job, r *Report) ([]Candidate, error) {
	var rows []Candidate
	err := retry(ctx, p.Retries, func() error {
		if p.MaxCalls > 0 && r.Attempts >= p.MaxCalls || p.MaxTokens > 0 && r.Tokens >= p.MaxTokens {
			return errBudget
		}
		r.Attempts++
		jobCtx, cancel := context.WithTimeout(ctx, p.JobTimeout)
		defer cancel()
		out, err := p.Runner.Run(jobCtx, j.prompt)
		if err != nil {
			return err
		}
		var tokens int
		rows, tokens, err = parseCodex(out)
		r.Tokens += tokens
		return err
	})
	return rows, err
}

var errBudget = errors.New("Codex usage limit reached")

func retry(ctx context.Context, retries int, do func() error) error {
	for i := 0; ; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err := do()
		if err == nil || i >= retries || errors.Is(err, errCityNotFound) || errors.Is(err, errBudget) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second << i):
		}
	}
}

func (p *Pipeline) Run(ctx context.Context, existing []Existing) Report {
	jobs, checked := p.jobs(existing)
	report := Report{Checked: checked, Jobs: len(jobs)}
	var candidates []Candidate
	unchecked := map[int64]bool{}
	for _, j := range jobs {
		rows, err := p.research(ctx, j, &report)
		if err != nil {
			report.Errors = append(report.Errors, j.name+": "+err.Error())
			for _, id := range j.ids {
				unchecked[id] = true
			}
		} else if j.edition != nil {
			p.lineup(&report, *j.edition, rows)
		} else {
			candidates = append(candidates, rows...)
		}
	}
	p.classify(ctx, &report, candidates, existing, unchecked)
	return report
}

func better(current, next Proposal) bool {
	if next.StartDate != current.StartDate {
		return next.StartDate < current.StartDate
	}
	return next.Confidence > current.Confidence
}

type classifier struct {
	known    map[int64]Proposal
	fresh    map[string]Proposal
	rejected map[string]bool
	report   *Report
}

func dedupeKey(name, city, start string) string {
	return normalize(name) + "|" + normalize(city) + "|" + start
}

func (p *Pipeline) problems(ctx context.Context, c Candidate, report *Report) ([]string, *Place) {
	problems := validate(c, p.Limits)
	if len(problems) > 0 {
		return problems, nil
	}
	var place *Place
	err := retry(ctx, p.Retries, func() error {
		var lookupErr error
		place, lookupErr = p.Geocoder.Lookup(ctx, c.City)
		return lookupErr
	})
	switch {
	case errors.Is(err, errCityNotFound):
		return []string{"city not found in France"}, nil
	case err != nil:
		report.Errors = append(report.Errors, c.City+": "+err.Error())
		return []string{err.Error()}, nil
	}
	return nil, place
}

func newProposal(c Candidate, place *Place) Proposal {
	return Proposal{
		Name:        c.Name,
		Description: c.Description,
		StartDate:   c.StartDate,
		EndDate:     c.EndDate,
		City:        place.City,
		Region:      place.Region,
		Latitude:    place.Latitude,
		Longitude:   place.Longitude,
		Image:       c.Image,
		Website:     c.Website,
		SourceURL:   c.SourceURL,
		Confidence:  c.Confidence,
	}
}

func (k *classifier) reject(c Candidate, problems []string) {
	key := dedupeKey(c.Name, c.City, c.StartDate)
	if k.rejected[key] {
		return
	}
	k.rejected[key] = true
	k.report.Rejected = append(k.report.Rejected, Rejection{c.Name, c.City, c.StartDate, c.SourceURL, problems})
}

func (k *classifier) addKnown(proposal Proposal, e *Existing) {
	id := e.ID
	proposal.ExistingID = &id
	proposal.PreviousName = e.Name
	proposal.PreviousStartDate = e.StartDate.Format(dateLayout)
	proposal.PreviousEndDate = e.EndDate.Format(dateLayout)
	if current, ok := k.known[id]; !ok || better(current, proposal) {
		k.known[id] = proposal
	}
}

func (k *classifier) addFresh(proposal Proposal) {
	key := dedupeKey(proposal.Name, proposal.City, proposal.StartDate)
	if current, ok := k.fresh[key]; !ok || proposal.Confidence > current.Confidence {
		k.fresh[key] = proposal
	}
}

func (k *classifier) collect() {
	for _, proposal := range k.known {
		if proposal.StartDate == proposal.PreviousStartDate && proposal.EndDate == proposal.PreviousEndDate {
			k.report.Unchanged = append(k.report.Unchanged, proposal)
		} else {
			k.report.Updates = append(k.report.Updates, proposal)
		}
	}
	for _, proposal := range k.fresh {
		k.report.New = append(k.report.New, proposal)
	}
}

func (k *classifier) collectStale(existing []Existing, today time.Time, unchecked map[int64]bool) {
	for _, e := range existing {
		if _, ok := k.known[e.ID]; ok || !dueForRecheck(e, existing, today) || hasSuccessor(e, k.report.New) {
			continue
		}
		stale := Stale{e.ID, e.Name, e.EndDate.Format(dateLayout)}
		if unchecked[e.ID] {
			k.report.Unchecked = append(k.report.Unchecked, stale)
		} else {
			k.report.StillStale = append(k.report.StillStale, stale)
		}
	}
}

func proposalBefore(a, b Proposal) bool {
	if a.StartDate != b.StartDate {
		return a.StartDate < b.StartDate
	}
	if a.Name != b.Name {
		return a.Name < b.Name
	}
	return a.City < b.City
}

func sortReport(report *Report) {
	for _, list := range [][]Proposal{report.New, report.Updates, report.Unchanged} {
		sort.Slice(list, func(i, j int) bool { return proposalBefore(list[i], list[j]) })
	}
	for _, list := range [][]Stale{report.StillStale, report.Unchecked} {
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	}
}

func (p *Pipeline) classify(ctx context.Context, report *Report, candidates []Candidate, existing []Existing, unchecked map[int64]bool) {
	k := &classifier{known: map[int64]Proposal{}, fresh: map[string]Proposal{}, rejected: map[string]bool{}, report: report}
	for _, raw := range candidates {
		c := clean(raw)
		problems, place := p.problems(ctx, c, report)
		if len(problems) > 0 {
			k.reject(c, problems)
			continue
		}
		proposal := newProposal(c, place)
		if e := edition(c, existing, p.Limits.Today); e != nil {
			k.addKnown(proposal, e)
		} else {
			k.addFresh(proposal)
		}
	}
	k.collect()
	k.collectStale(existing, p.Limits.Today, unchecked)
	sortReport(report)
}
