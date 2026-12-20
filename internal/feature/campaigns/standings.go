package campaigns

import (
	"sort"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type standingsEntry = struct {
	ChapterScores *[]struct {
		ChapterId api.Slug `json:"chapterId"`
		Score     float32  `json:"score"`
	} `json:"chapterScores,omitempty"`
	DisplayName string    `json:"displayName"`
	FlockId     *api.ULID `json:"flockId,omitempty"`
	PlayerId    *api.ULID `json:"playerId,omitempty"`
	Rank        int       `json:"rank"`
	Total       float32   `json:"total"`
}

// mergeStandings adds the chapter's per-player totals; an entry's campaign
// total is the sum of its chapter scores, and entries are ranked by it.
func mergeStandings(have api.Standings, chapterID string, sb api.Scoreboard, flocks map[string]string) api.Standings {
	byPlayer := map[string]*standingsEntry{}
	var order []string
	for i := range have.Entries {
		e := have.Entries[i]
		if e.PlayerId != nil {
			byPlayer[*e.PlayerId] = &e
			order = append(order, *e.PlayerId)
		}
	}
	for _, p := range sb.Players {
		e := byPlayer[p.PlayerId]
		if e == nil {
			pid := p.PlayerId
			e = &standingsEntry{DisplayName: p.DisplayName, PlayerId: &pid}
			if f, ok := flocks[pid]; ok {
				e.FlockId = &f
			}
			byPlayer[pid] = e
			order = append(order, pid)
		}
		scores := []struct {
			ChapterId api.Slug `json:"chapterId"`
			Score     float32  `json:"score"`
		}{}
		if e.ChapterScores != nil {
			for _, cs := range *e.ChapterScores {
				if cs.ChapterId != chapterID {
					scores = append(scores, cs)
				}
			}
		}
		scores = append(scores, struct {
			ChapterId api.Slug `json:"chapterId"`
			Score     float32  `json:"score"`
		}{ChapterId: chapterID, Score: p.Total})
		e.ChapterScores = &scores
		e.Total = 0
		for _, cs := range scores {
			e.Total += cs.Score
		}
	}
	entries := make([]standingsEntry, 0, len(order))
	for _, id := range order {
		entries = append(entries, *byPlayer[id])
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Total > entries[j].Total })
	for i := range entries {
		entries[i].Rank = i + 1
	}
	have.Entries = entries
	return have
}
