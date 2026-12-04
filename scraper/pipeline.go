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

func (p *Pipeline) classify(ctx context.Context, report *Report, candidates []Candidate, existing []Existing, unchecked map[int64]bool) {
	known := map[int64]Proposal{}
	fresh := map[string]Proposal{}
	rejected := map[string]bool{}
	for _, raw := range candidates {
		c := clean(raw)
		problems := validate(c, p.Limits)
		var place *Place
		if len(problems) == 0 {
			var err error
			place, err = p.Geocoder.Lookup(ctx, c.City)
			if errors.Is(err, errCityNotFound) {
				problems = append(problems, "city not found in France")
			} else if err != nil {
				problems = append(problems, err.Error())
			}
		}
		if len(problems) > 0 {
			key := normalize(c.Name) + "|" + normalize(c.City) + "|" + c.StartDate
			if !rejected[key] {
				rejected[key] = true
				report.Rejected = append(report.Rejected, Rejection{c.Name, c.City, c.StartDate, c.SourceURL, problems})
			}
			continue
		}
		proposal := Proposal{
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
		if e := findExisting(c, existing); e != nil {
			id := e.ID
			proposal.ExistingID = &id
			proposal.PreviousName = e.Name
			proposal.PreviousStartDate = e.StartDate.Format(dateLayout)
			proposal.PreviousEndDate = e.EndDate.Format(dateLayout)
			if current, ok := known[id]; !ok || better(current, proposal) {
				known[id] = proposal
			}
			continue
		}
		key := normalize(c.Name) + "|" + normalize(place.City) + "|" + c.StartDate
		if current, ok := fresh[key]; !ok || proposal.Confidence > current.Confidence {
			fresh[key] = proposal
		}
	}
	for _, proposal := range known {
		if proposal.StartDate == proposal.PreviousStartDate && proposal.EndDate == proposal.PreviousEndDate {
			report.Unchanged = append(report.Unchanged, proposal)
		} else {
			report.Updates = append(report.Updates, proposal)
		}
	}
	for _, proposal := range fresh {
		report.New = append(report.New, proposal)
	}
	for _, e := range existing {
		if _, ok := known[e.ID]; ok || !e.EndDate.Before(p.Limits.Today) {
			continue
		}
		stale := Stale{e.ID, e.Name, e.EndDate.Format(dateLayout)}
		if unchecked[e.ID] {
			report.Unchecked = append(report.Unchecked, stale)
		} else {
			report.StillStale = append(report.StillStale, stale)
		}
	}
	for _, list := range [][]Proposal{report.New, report.Updates, report.Unchanged} {
		sort.Slice(list, func(i, j int) bool {
			if list[i].StartDate != list[j].StartDate {
				return list[i].StartDate < list[j].StartDate
			}
			if list[i].Name != list[j].Name {
				return list[i].Name < list[j].Name
			}
			return list[i].City < list[j].City
		})
	}
	for _, list := range [][]Stale{report.StillStale, report.Unchecked} {
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	}
}
