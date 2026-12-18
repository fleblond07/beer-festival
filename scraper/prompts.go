package main

import (
	"fmt"
	"strings"
)

const rules = `Rules:
- Only beer events held in France: beer festivals, salons de la bière, fêtes de la bière, craft brewers' fairs. Not wine, not general food fairs, not a single bar's tap takeover.
- Only the next edition that ends on or after %s and starts before %s.
- The dates of that exact edition, with the year, must be written on a page you fetched or in a search result that is clearly about that edition. Put that page in source_url.
- Never infer dates from a previous edition or from "usually in September". If the year or the days are not stated, leave the festival out.
- city: the French commune name only, no postcode or department.
- website: the festival's official site or page; use an aggregator only if there is no official page.
- image: a direct image URL from the official page if one is obvious, otherwise "".
- description: one short sentence in French.
- confidence: from 0 to 1, how sure you are that the dates are correct for that edition.
- existing_id: the id from the known festivals list when it is the same festival, otherwise null.
- Return an empty list rather than uncertain entries.`

func knownLines(festivals []Existing) string {
	var b strings.Builder
	for _, f := range festivals {
		fmt.Fprintf(&b, "- id=%d | %s | %s | last known dates %s to %s | %s\n",
			f.ID, oneLine(f.Name), oneLine(f.City), f.StartDate.Format(dateLayout), f.EndDate.Format(dateLayout), oneLine(f.Website))
	}
	return b.String()
}

var regionGroups = [][]string{
	{"Hauts-de-France", "Normandie", "Île-de-France"},
	{"Grand Est", "Bourgogne-Franche-Comté", "Centre-Val de Loire"},
	{"Bretagne", "Pays de la Loire", "Nouvelle-Aquitaine"},
	{"Auvergne-Rhône-Alpes", "Provence-Alpes-Côte d'Azur", "Occitanie", "Corse"},
}

func recheckPrompt(today, horizon string, batch []Existing) string {
	return fmt.Sprintf(`You keep a French beer festival calendar up to date. For each festival below, find the dates of its next edition.
Work through every festival in the list, one at a time: search for its name, city and the coming year, fetch its website, and if that has nothing yet, look at the organiser's social pages, the town's agenda, local press and beer event calendars. Festivals are sometimes renamed or move venue within the same town.
Return one entry per festival whose next edition you found, with existing_id set.

Known festivals:
%s
Today is %s.
%s`, knownLines(batch), today, fmt.Sprintf(rules, today, horizon))
}

func discoverPrompt(today, horizon string, regions []string, known []Existing) string {
	return fmt.Sprintf(`You keep a French beer festival calendar up to date. Find beer festivals in these regions of France that are not in the list below: %s.
Run many searches in French, for each region and its main cities and departments: festival bière, festival de la bière artisanale, salon des brasseurs, fête de la bière, bière de Noël, beer fest. Also look at beer event calendars and regional brewers' associations. Fetch the pages to confirm dates.
Aim for as many confirmed festivals as you can find.

Known festivals, do not return these:
%s
Today is %s.
%s`, strings.Join(regions, ", "), knownLines(known), today, fmt.Sprintf(rules, today, horizon))
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
