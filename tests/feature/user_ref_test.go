package feature_test

import (
	"testing"
	"uuid"

	"go.laravel.com/db"

	"github.com/framebuffers/alexandria/database/factories"
	"github.com/framebuffers/alexandria/tests"
)

func TestEveryUserGetsARandomRefOfTheirOwn(t *testing.T) {
	client := tests.New(t)

	first, second := client.Create(factories.User), client.Create(factories.User)

	if first.Ref == (uuid.UUID{}) || first.Ref == second.Ref {
		t.Fatalf("got %v and %v", first.Ref, second.Ref)
	}
}

func TestOnlyTheFrameworkTablesKnowTheSequentialUserID(t *testing.T) {
	client := tests.New(t)

	columns, err := db.Table("information_schema.columns").
		Where("table_schema", "=", db.Raw("current_schema()")).
		Where("column_name", "=", "user_id").
		Where("table_name", "!=", "sessions").
		Count(client.Context())
	if err != nil || columns != 0 {
		t.Fatalf("%d tables hold user_id, %v", columns, err)
	}
}

func TestNoLoginHashIsStored(t *testing.T) {
	client := tests.New(t)
	setupNewUser(client, "key-one").AssertSuccessful()

	columns, err := db.Table("information_schema.columns").
		Where("table_schema", "=", db.Raw("current_schema()")).
		Where("table_name", "=", "users").
		Where("column_name", "=", "password").
		Count(client.Context())
	if err != nil || columns != 0 {
		t.Fatalf("users holds a password column, %v", err)
	}
}
