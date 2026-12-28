// Package settings keeps the owner's settings, by name.
package settings

import (
	"context"

	"go.laravel.com/db"
)

const (
	CycleDay = "cycle_day" // the day of the month a cycle starts on
	Started  = "started"   // when the app first started
	BankName = "bank:"     // starts the name of a renamed bank
)

// All returns every setting.
func All(ctx context.Context) (map[string]string, error) {
	return pairs(ctx, "settings", "value")
}

// Get returns a setting, or nothing when it was never saved.
func Get(ctx context.Context, key string) (string, error) {
	value, err := db.Table("settings").WhereEq("key", key).Value[string](ctx, "value")
	if db.IsNotFound(err) {
		return "", nil
	}
	return value, err
}

func Set(ctx context.Context, key, value string) error {
	_, err := db.Table("settings").Upsert(ctx, []db.Values{{"key": key, "value": value}}, []string{"key"}, []string{"value"})
	return err
}

func Remove(ctx context.Context, key string) error {
	_, err := db.Table("settings").WhereEq("key", key).Delete(ctx)
	return err
}

// Answers returns what the owner said about payments and shops.
func Answers(ctx context.Context) (map[string]string, error) {
	return pairs(ctx, "answers", "answer")
}

// SetAnswer saves an answer. An empty one takes it back.
func SetAnswer(ctx context.Context, key, answer string) error {
	if answer == "" {
		_, err := db.Table("answers").WhereEq("key", key).Delete(ctx)
		return err
	}
	_, err := db.Table("answers").Upsert(ctx, []db.Values{{"key": key, "answer": answer}}, []string{"key"}, []string{"answer"})
	return err
}

func pairs(ctx context.Context, table, column string) (map[string]string, error) {
	type pair struct{ Key, Value string }
	rows, err := db.Table(table).Select("key", column+" as value").Get[pair](ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.Key] = row.Value
	}
	return out, nil
}
