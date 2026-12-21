package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
)

// CatalogNorm is what a user knows about a norm from their own requests: enough to find it again
// without asking BCN. RetrievedAt is when BCN last sent it, which reuse has to state.
type CatalogNorm struct {
	ID          int64             `json:"-"`
	UserRef     uuid.UUID         `json:"-"`
	NormID      int64             `json:"id"`
	Type        string            `json:"type"`
	Number      string            `json:"number"`
	Title       string            `json:"title"`
	PublishedOn string            `json:"publishedOn"`
	Agencies    db.JSON[[]string] `json:"agencies"`
	Subjects    db.JSON[[]string] `json:"subjects"`
	// Repealed and ValidUntil are as of StatusRetrievedAt, which lists and searches do not move:
	// they say nothing about either. Repealed is nil, and ValidUntil blank, until the norm is fetched.
	// A blank ValidUntil on a fetched norm means BCN gave no end.
	Repealed          *bool      `json:"repealed"`
	ValidUntil        string     `json:"validUntil"`
	StatusRetrievedAt *time.Time `json:"statusRetrievedAt"`
	FirstRetrievedAt  time.Time  `json:"firstRetrievedAt"`
	RetrievedAt       time.Time  `json:"retrievedAt"`
}
