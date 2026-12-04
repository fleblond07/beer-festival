package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

type Pipeline struct {
	Runner     Runner
	Geocoder   *Geocoder
	Limits     Limits
	BatchSize  int
	Parallel   int
	JobTimeout time.Duration
	RecheckAll bool
}

type job struct {
	name   string
	prompt string
	ids    []int64
}

type jobResult struct {
	candidates []Candidate
	cost       float64
	err        error
}

func (p *Pipeline) jobs(existing []Existing) ([]job, int) {
	today := p.Limits.Today.Format(dateLayout)
	horizon := p.Limits.Horizon.Format(dateLayout)
	var due []Existing
	for _, e := range existing {
		if p.RecheckAll || e.EndDate.Before(p.Limits.Today) {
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
		jobs = append(jobs, job{fmt.Sprintf("recheck %d/%d", i/size+1, total), recheckPrompt(today, horizon, batch), ids})
	}
	for i, regions := range regionGroups {
		jobs = append(jobs, job{fmt.Sprintf("discover %d/%d", i+1, len(regionGroups)), discoverPrompt(today, horizon, regions, existing), nil})
	}
	return jobs, len(due)
}

func (p *Pipeline) runJobs(ctx context.Context, jobs []job) []jobResult {
	results := make([]jobResult, len(jobs))
	slots := make(chan struct{}, max(p.Parallel, 1))
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			jobCtx, cancel := context.WithTimeout(ctx, p.JobTimeout)
			defer cancel()
			out, err := p.Runner.Run(jobCtx, j.prompt)
			if err != nil {
				results[i].err = err
				return
			}
			results[i].candidates, results[i].cost, results[i].err = parseClaude(out)
		}()
	}
	wg.Wait()
	return results
}

func (p *Pipeline) Run(ctx context.Context, existing []Existing) Report {
	jobs, checked := p.jobs(existing)
	report := Report{Checked: checked, Jobs: len(jobs)}
	var candidates []Candidate
	unchecked := map[int64]bool{}
	for i, result := range p.runJobs(ctx, jobs) {
		report.CostUSD += result.cost
		if result.err != nil {
			report.Errors = append(report.Errors, jobs[i].name+": "+result.err.Error())
			for _, id := range jobs[i].ids {
				unchecked[id] = true
			}
		}
		candidates = append(candidates, result.candidates...)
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

func (p *Pipeline) problems(ctx context.Context, c Candidate) ([]string, *Place) {
	problems := validate(c, p.Limits)
	if len(problems) > 0 {
		return problems, nil
	}
	place, err := p.Geocoder.Lookup(ctx, c.City)
	switch {
	case errors.Is(err, errCityNotFound):
		return []string{"city not found in France"}, nil
	case err != nil:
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
		if _, ok := k.known[e.ID]; ok || !e.EndDate.Before(today) {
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
		problems, place := p.problems(ctx, c)
		if len(problems) > 0 {
			k.reject(c, problems)
			continue
		}
		proposal := newProposal(c, place)
		if e := findExisting(c, existing); e != nil {
			k.addKnown(proposal, e)
		} else {
			k.addFresh(proposal)
		}
	}
	k.collect()
	k.collectStale(existing, p.Limits.Today, unchecked)
	sortReport(report)
}
