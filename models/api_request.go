package models

import (
	"time"
	"uuid"
)

// APIRequest is one request made with a token. It keeps the route's pattern and never the URL:
// search text and other query values can be personal.
type APIRequest struct {
	ID         int64     `json:"id"`
	UserRef    uuid.UUID `json:"-"`
	TokenID    int64     `json:"tokenId"`
	Route      string    `json:"route"`
	NormID     *int64    `json:"normId"`
	Status     int       `json:"status"`
	DurationMs int64     `json:"durationMs" db:"duration_ms"`
	CallKey    string    `json:"-"`
	CreatedAt  time.Time `json:"createdAt"`
}
