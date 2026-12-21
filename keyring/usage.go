package keyring

import (
	"context"
	"crypto/rand"
	"time"
	_ "time/tzdata" // the runtime image may not have it
	"uuid"

	"go.laravel.com/db"

	"github.com/framebuffers/alexandria/models"
)

// UsageWarningFrom is how many calls in 24 hours start a warning. BCN allows most keys 500, so this
// is a heads-up and nothing is ever refused.
const UsageWarningFrom = 400

// santiago is where BCN is, and whose calendar days the usage page shows.
var santiago, _ = time.LoadLocation("America/Santiago")

// Today is the day in Santiago that a call made now is listed under.
func Today() string {
	return time.Now().In(santiago).Format(time.DateOnly)
}

// RecordCall notes one call to BCN with a credential, made for the request requestKey names.
func RecordCall(ctx context.Context, credentialID int64, requestKey string) error {
	_, err := db.Table("credential_usage").InsertOrIgnore(ctx, db.Values{
		"credential_id": credentialID,
		"day":           Today(),
		"call_key":      rand.Text(),
		"request_key":   requestKey,
		"created_at":    time.Now(),
	})
	return err
}

// RecentCalls counts the calls made with this key in the last 24 hours, including any made before
// it was stored again. BCN's 24 hours start at the first call, so this is never below its count.
// The same key under another account is counted there: the two cannot be linked.
func RecentCalls(ctx context.Context, credential models.Credential) (int, error) {
	sameKey := db.Table("credentials").Select("id").
		Where("user_ref", "=", credential.UserRef).
		Where("fingerprint", "=", credential.Fingerprint)
	return db.Table("credential_usage").
		WhereIn("credential_id", sameKey).
		Where("created_at", ">", time.Now().Add(-24*time.Hour)).
		Count(ctx)
}

// DayUsage is how many calls one user made to BCN in a day.
type DayUsage struct {
	Day   time.Time
	Calls int64
}

// CallsByDay counts the user's calls with every key they have stored, newest day first.
func CallsByDay(ctx context.Context, userRef uuid.UUID, days int) ([]DayUsage, error) {
	theirs := db.Table("credentials").Select("id").Where("user_ref", "=", userRef)
	return db.Table("credential_usage").
		Select("day").
		SelectRaw("count(*) as calls").
		WhereIn("credential_id", theirs).
		GroupBy("day").
		OrderByDesc("day").
		Limit(days).
		Get[DayUsage](ctx)
}
