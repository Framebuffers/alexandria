package sessions

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/vault"
)

// limit is one count of password attempts.
type limit struct {
	key  string
	rate rate.Limit
}

// limitsFor counts password guesses per account and per address, wherever the password is asked
// for. Every guess costs 64 MiB of Argon2.
func limitsFor(r *web.Request, email string) []limit {
	return []limit{
		{"login:" + strings.ToLower(email) + "|" + r.IP(), rate.PerMinute(5)},
		{"login-ip:" + r.IP(), rate.PerMinute(20)},
	}
}

// attempt counts a guess before the password is looked at, in one atomic step: checking first and
// counting a failure later lets simultaneous requests all pass the check. It returns the refusal
// when a limit is used up.
func attempt(r *web.Request, limits []limit, field string) *web.Response {
	for _, l := range limits {
		_, err := rate.Attempt(r, l.key, l.rate)
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return tooManyAttempts(field, tooMany.RetryAfter)
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	return nil
}

// refused answers a wrong password. It says at once if that was the last attempt, not after the
// next one.
func refused(r *web.Request, limits []limit, field, message string) *web.Response {
	if wait, err := cooldown(r, limits); err == nil && wait > 0 {
		return tooManyAttempts(field, wait)
	}
	return web.Invalid(field, message)
}

// clearAccount forgets the account's count after a right password. The address keeps its own, so
// that someone with an account cannot reset it between guesses at others.
func clearAccount(r *web.Request, limits []limit) {
	if err := rate.Clear(r, limits[0].key); err != nil {
		r.Report(err)
	}
}

// cooldown is how long until another attempt is allowed, or zero. A limit does not reset at once:
// after its burst it gives one attempt back at a time, so five a minute is one every 12 seconds.
func cooldown(r *web.Request, limits []limit) (time.Duration, error) {
	var longest time.Duration
	for _, l := range limits {
		_, err := rate.Check(r, l.key, l.rate)
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			longest = max(longest, tooMany.RetryAfter)
		} else if err != nil {
			return 0, err
		}
	}
	return longest, nil
}

// tooManyAttempts refuses a password. retryAfter is the seconds the form stays disabled.
func tooManyAttempts(field string, wait time.Duration) *web.Response {
	seconds := int(math.Ceil(wait.Seconds()))
	return web.Fail(&web.InputError{Fields: validation.Errors{
		{Field: field, Messages: []string{"Too many attempts."}},
		{Field: "retryAfter", Messages: []string{strconv.Itoa(seconds)}},
	}})
}

// ConfirmPassword asks a logged-in person for their password again, before something that outlasts
// the session. It returns their data key, or the response to send instead.
func ConfirmPassword(r *web.Request, password string) ([]byte, *web.Response) {
	user := models.CurrentUser(r)
	limits := limitsFor(r, user.Email)
	if response := attempt(r, limits, "password"); response != nil {
		return nil, response
	}

	dataKey, err := keyring.Unlock(r, user.Ref, password)
	if errors.Is(err, vault.ErrOpen) {
		return nil, refused(r, limits, "password", "That password is not right.")
	}
	if err != nil {
		return nil, web.Fail(err)
	}
	clearAccount(r, limits)
	return dataKey, nil
}
