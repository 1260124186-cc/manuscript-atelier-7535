package review

import (
	"example.com/manuscript-atelier/internal/domain"
	"sort"
	"time"
)

type Event struct {
	ReviewID   string    `json:"review_id"`
	RevisionID string    `json:"revision_id"`
	Decision   string    `json:"decision"`
	Reviewer   string    `json:"reviewer"`
	At         time.Time `json:"at"`
}

func BuildTimeline(reviews []domain.Review) []Event {
	events := make([]Event, 0, len(reviews))
	for _, review := range reviews {
		events = append(events, Event{ReviewID: review.ID, RevisionID: review.RevisionID, Decision: Label(review.Decision), Reviewer: review.Reviewer, At: review.CreatedAt})
	}
	sort.Slice(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	return events
}
func Latest(events []Event) (Event, bool) {
	if len(events) == 0 {
		return Event{}, false
	}
	return events[len(events)-1], true
}
