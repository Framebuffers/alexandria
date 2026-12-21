// Package catalog keeps each user's record of the norms their own requests returned.
package catalog

import (
	"context"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/models"
)

// Record adds or refreshes the norms in a user's catalogue. Doing it again only moves RetrievedAt.
// BCN's services do not all send every field, so a blank one leaves what is already known.
func Record(ctx context.Context, userRef uuid.UUID, norms []models.CatalogNorm) error {
	now := time.Now()
	// Rows are written in groups that fill the same columns, as one statement updates one set.
	groups := map[[7]bool][]db.Values{}
	seen := map[int64]bool{}
	for _, norm := range norms {
		// One statement cannot write the same row twice.
		if norm.NormID <= 0 || seen[norm.NormID] {
			continue
		}
		seen[norm.NormID] = true
		filled := [7]bool{
			norm.Number != "", norm.Title != "", norm.PublishedOn != "",
			norm.Type != "", len(norm.Agencies.V) > 0, len(norm.Subjects.V) > 0,
			norm.Repealed != nil,
		}
		var statusAt *time.Time
		if norm.Repealed != nil {
			statusAt = &now
		}
		groups[filled] = append(groups[filled], db.Values{
			"user_ref":            userRef,
			"norm_id":             norm.NormID,
			"number":              norm.Number,
			"title":               norm.Title,
			"published_on":        norm.PublishedOn,
			"type":                norm.Type,
			"agencies":            list(norm.Agencies.V),
			"subjects":            list(norm.Subjects.V),
			"repealed":            norm.Repealed,
			"valid_until":         norm.ValidUntil,
			"status_retrieved_at": statusAt,
			"first_retrieved_at":  now,
			"retrieved_at":        now,
		})
	}

	for filled, rows := range groups {
		update := []string{"retrieved_at"}
		for i, column := range []string{"number", "title", "published_on", "type", "agencies", "subjects"} {
			if filled[i] {
				update = append(update, column)
			}
		}
		// The status goes together, so that an end BCN has since removed is cleared.
		if filled[6] {
			update = append(update, "repealed", "valid_until", "status_retrieved_at")
		}
		if _, err := db.Table("catalog_norms").Upsert(ctx, rows, []string{"user_ref", "norm_id"}, update); err != nil {
			return err
		}
	}
	return nil
}

// list stores names trimmed, and an absent list as [] and not null.
func list(names []string) db.JSON[[]string] {
	trimmed := []string{}
	for _, name := range names {
		if name = strings.TrimSpace(name); name != "" {
			trimmed = append(trimmed, name)
		}
	}
	return db.JSON[[]string]{V: trimmed}
}

// Filters narrow a search. A blank one matches everything. Text matches any part, ignoring case.
type Filters struct {
	Text    string // in the title or the number
	Type    string // the whole type name, such as "Ley"
	Agency  string
	Subject string
	From    string // published on or after, as 2006-01-02
	To      string // published on or before
}

// Search returns the user's norms that match, latest retrieved first.
func Search(ctx context.Context, userRef uuid.UUID, filters Filters, limit int) ([]models.CatalogNorm, error) {
	query := model.Query[models.CatalogNorm]().Where("user_ref", "=", userRef)
	if filters.Text != "" {
		pattern := contains(filters.Text)
		query = query.WhereGroup(func(q *model.Builder[models.CatalogNorm]) *model.Builder[models.CatalogNorm] {
			return q.WhereLike("title", pattern, false).OrWhereLike("number", pattern, false)
		})
	}
	if filters.Type != "" {
		query = query.WhereLike("type", escape(filters.Type), false)
	}
	if filters.Agency != "" {
		query = query.WhereRaw("agencies::text ilike ?", contains(filters.Agency))
	}
	if filters.Subject != "" {
		query = query.WhereRaw("subjects::text ilike ?", contains(filters.Subject))
	}
	// An unknown date is stored blank and matches no range.
	if filters.From != "" || filters.To != "" {
		query = query.Where("published_on", "!=", "")
	}
	if filters.From != "" {
		query = query.Where("published_on", ">=", filters.From)
	}
	if filters.To != "" {
		query = query.Where("published_on", "<=", filters.To)
	}
	return query.OrderByDesc("retrieved_at").OrderBy("norm_id").Limit(limit).Get(ctx)
}

// Find returns one norm of the user's catalogue, or nil when it is not there.
func Find(ctx context.Context, userRef uuid.UUID, normID int64) (*models.CatalogNorm, error) {
	found, err := model.Query[models.CatalogNorm]().
		Where("user_ref", "=", userRef).
		Where("norm_id", "=", normID).
		Get(ctx)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}

// escape keeps the caller's % and _ as text, not wildcards.
func escape(text string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
}

func contains(text string) string {
	return "%" + escape(text) + "%"
}
