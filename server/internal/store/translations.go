package store

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// TranslationRow is one word an administrator has set for a language. Text
// is the word as people see it. Source is the English it was translated
// from, kept so the screen can say when the English has moved on. Reviewed
// is whether someone has read the word back. Blank text puts the word back
// to the app's own.
type TranslationRow struct {
	Key      string `json:"key"`
	Text     string `json:"text"`
	Source   string `json:"source"`
	Reviewed bool   `json:"reviewed"`
}

// OrgWords starts the key of every word this organization wrote itself: its
// objects, fields, forms and the rest. Only the server knows them, so it puts
// them into its own answers. Every other key is the web app's.
const OrgWords = "org."

// orgWordsEnd is the first key after all of those: '/' follows '.'.
const orgWordsEnd = "org/"

// SavedTranslations is one language's saved words, in key order.
func SavedTranslations(ctx context.Context, d *db.DB, code string) ([]TranslationRow, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT word_key, word, source, reviewed FROM translations
		WHERE language = $1 AND word <> '' ORDER BY word_key`, code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saved := []TranslationRow{}
	for rows.Next() {
		var one TranslationRow
		if err := rows.Scan(&one.Key, &one.Text, &one.Source, &one.Reviewed); err != nil {
			return nil, err
		}
		saved = append(saved, one)
	}
	return saved, rows.Err()
}

// SaveTranslations writes the words it is given and no others. Each is a row
// of its own, so people saving different words at once keep all of them. A
// word put back to the app's own keeps its row, blank: the row's count of
// changes is part of the language's stamp, which must never repeat.
func SaveTranslations(ctx context.Context, d *db.DB, code string, words []TranslationRow) error {
	// In one order, so two people saving the same words never wait on each
	// other in a circle.
	words = slices.Clone(words)
	slices.SortStableFunc(words, func(a, b TranslationRow) int { return strings.Compare(a.Key, b.Key) })
	return d.InTx(ctx, func(d *db.DB) error {
		for _, one := range words {
			key, text := strings.TrimSpace(one.Key), strings.TrimSpace(one.Text)
			if key == "" {
				continue
			}
			if _, err := d.Write.ExecContext(ctx, `INSERT INTO translations (language, word_key, word, source, reviewed, changes, updated_at)
				VALUES ($1, $2, $3, $4, $5, 1, $6)
				ON CONFLICT (language, word_key) DO UPDATE SET word = excluded.word, source = excluded.source,
				reviewed = excluded.reviewed, changes = translations.changes + 1, updated_at = excluded.updated_at`,
				code, key, text, strings.TrimSpace(one.Source), one.Reviewed && text != "", d.Time(time.Now())); err != nil {
				return err
			}
		}
		return nil
	})
}

// AppWords is what has been saved over the web app's own words.
func AppWords(ctx context.Context, d *db.DB, code string) (map[string]string, error) {
	return words(ctx, d, `SELECT word_key, word FROM translations
		WHERE language = $1 AND word <> '' AND (word_key < $2 OR word_key >= $3)`, code, OrgWords, orgWordsEnd)
}

// OrganizationWords is a language's words for what the organization wrote.
func OrganizationWords(ctx context.Context, d *db.DB, code string) (map[string]string, error) {
	return words(ctx, d, `SELECT word_key, word FROM translations
		WHERE language = $1 AND word <> '' AND word_key >= $2 AND word_key < $3`, code, OrgWords, orgWordsEnd)
}

func words(ctx context.Context, d *db.DB, query string, args ...any) (map[string]string, error) {
	rows, err := d.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var key, text string
		if err := rows.Scan(&key, &text); err != nil {
			return nil, err
		}
		out[key] = text
	}
	return out, rows.Err()
}

// TranslationStamps is a number for each language with saved words, which
// goes up with every word saved. A browser keeps the words and the stamp they
// came with, and asks again only when the stamp has changed.
func TranslationStamps(ctx context.Context, d *db.DB) (map[string]int64, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT language, CAST(SUM(changes) AS BIGINT) FROM translations
		WHERE word_key < $1 OR word_key >= $2 GROUP BY language`, OrgWords, orgWordsEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stamps := map[string]int64{}
	for rows.Next() {
		var code string
		var stamp int64
		if err := rows.Scan(&code, &stamp); err != nil {
			return nil, err
		}
		stamps[code] = stamp
	}
	return stamps, rows.Err()
}
