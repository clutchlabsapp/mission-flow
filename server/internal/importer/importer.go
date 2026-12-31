package importer

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
	"github.com/google/uuid"
)

// MaxRows is enough for moving off a spreadsheet and small enough to hold
// the file and its results in memory. Bigger wants a queue.
const MaxRows = 5000

// Preview is what the mapping screen needs.
type Preview struct {
	// Columns are the headings, or A, B, C… when row one is data.
	Columns   []string   `json:"columns"`
	Sample    [][]string `json:"sample"`
	TotalRows int        `json:"totalRows"`
	// Suggested maps a column index to the field its heading names.
	Suggested map[int]string `json:"suggested"`
}

// ReadFile is a file's rows, read one way for both preview and run.
func ReadFile(content []byte) ([][]string, error) {
	text, ok := Text(content)
	if !ok {
		return nil, api.Fail(http.StatusBadRequest, "This file is not text the app can read")
	}
	rows := Rows(text, GuessSeparator(text))
	if len(rows) == 0 {
		return nil, api.Fail(http.StatusBadRequest, "This file has no rows")
	}
	return rows, nil
}

// MakePreview names the columns and suggests a field for each heading.
func MakePreview(rows [][]string, hasHeader bool, schema meta.ObjectSchema) Preview {
	width := 0
	for _, row := range rows {
		width = max(width, len(row))
	}
	var heading []string
	body := rows
	if hasHeader && len(rows) > 0 {
		heading, body = rows[0], rows[1:]
	}
	columns := make([]string, width)
	for i := range columns {
		if i < len(heading) && strings.TrimSpace(heading[i]) != "" {
			columns[i] = strings.TrimSpace(heading[i])
		} else {
			columns[i] = ColumnLetter(i)
		}
	}
	preview := Preview{Columns: columns, Sample: body[:min(len(body), 5)], TotalRows: len(body), Suggested: map[int]string{}}
	if preview.Sample == nil {
		preview.Sample = [][]string{}
	}
	if hasHeader {
		preview.Suggested = Suggest(columns, schema)
	}
	return preview
}

// ColumnLetter is a spreadsheet column name: A … Z, AA, AB ….
func ColumnLetter(index int) string {
	name := ""
	for {
		name = string(rune('A'+index%26)) + name
		index = index/26 - 1
		if index < 0 {
			return name
		}
	}
}

func matchKey(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, text)
}

// RecordID is the column mapping that holds a record's own ID, as an export
// writes it. A row with one updates that record; a blank one makes a new
// record. Fields can't be named id, so it never stands for a field.
const RecordID = "id"

// Suggest matches headings to writable fields by label or API name,
// ignoring case, spaces and punctuation: "First Name", "first_name" and
// "firstname" all land on firstName. "ID" and "Record ID" land on the
// record's own ID.
func Suggest(columns []string, schema meta.ObjectSchema) map[int]string {
	byKey := map[string]string{"id": RecordID, "recordid": RecordID}
	for _, field := range writable(schema) {
		byKey[matchKey(field.Label)] = field.APIName
		byKey[matchKey(field.APIName)] = field.APIName
	}
	suggested := map[int]string{}
	for i, column := range columns {
		if name, ok := byKey[matchKey(column)]; ok {
			suggested[i] = name
		}
	}
	return suggested
}

func writable(schema meta.ObjectSchema) []meta.FieldDef {
	var fields []meta.FieldDef
	for _, field := range schema.Fields {
		if !field.IsComputed() && field.Type != meta.TypeAutoNumber && field.Type != meta.TypeRepeat {
			fields = append(fields, field)
		}
	}
	return fields
}

// Mapping is how a file's columns land on fields.
type Mapping struct {
	// Columns maps a column index to a field; columns left out are ignored.
	Columns   map[int]string `json:"columns"`
	HasHeader bool           `json:"hasHeader"`
	// MatchField decides whether a row is an existing record; nil creates
	// one for every row.
	MatchField *string `json:"matchField"`
}

// Problem is a row that failed, by its line in the file, header counted,
// so it matches what the person sees in their spreadsheet.
type Problem struct {
	Line    int    `json:"line"`
	Outcome string `json:"outcome"`
	Message string `json:"message"`
}

// Result is what an import did, or would do. Only failures are listed:
// 4,000 good rows need no 4,000 lines saying so.
type Result struct {
	DryRun   bool      `json:"dryRun"`
	Created  int       `json:"created"`
	Updated  int       `json:"updated"`
	Failed   int       `json:"failed"`
	Skipped  int       `json:"skipped"`
	Problems []Problem `json:"problems"`
}

// Importer loads rows into one object as its service's caller.
type Importer struct {
	Service *records.Service
	Schema  meta.ObjectSchema
}

// Run imports the rows. A dry run is the real thing, rolled back, so its
// answers cannot differ from a real run's. A real run commits row by row:
// a bad row is reported and the rest go on, and no transaction stays open
// long enough to hold back the event feed.
func (im Importer) Run(ctx context.Context, rows [][]string, mapping Mapping, dryRun bool) (Result, error) {
	if !im.Service.Caller.Object(im.Schema.APIName).Create {
		return Result{}, api.Fail(http.StatusForbidden, "You cannot create "+im.Schema.LabelPlural)
	}
	firstLine := 1
	if mapping.HasHeader && len(rows) > 0 {
		rows, firstLine = rows[1:], 2
	}
	if len(rows) > MaxRows {
		return Result{}, api.Fail(http.StatusRequestEntityTooLarge,
			fmt.Sprintf("This file has %d rows; %d is the most one import can take", len(rows), MaxRows))
	}
	if err := im.check(mapping); err != nil {
		return Result{}, err
	}
	result := Result{DryRun: dryRun, Problems: []Problem{}}
	if !dryRun {
		for i, row := range rows {
			before := result
			err := im.Service.Write(ctx, "import row", func(tx *db.Tx) error {
				return im.row(ctx, tx, row, mapping, &result)
			})
			if err != nil {
				// The row was counted before its save was refused.
				result = before
			}
			im.failed(err, firstLine+i, &result)
		}
		return result, nil
	}
	tx, err := im.Service.DB.Write.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback()
	for i, row := range rows {
		if _, err := tx.ExecContext(ctx, "SAVEPOINT import_row"); err != nil {
			return Result{}, err
		}
		before := result
		err := im.row(ctx, tx, row, mapping, &result)
		if err != nil {
			result.Created, result.Updated = before.Created, before.Updated
			if _, rollbackErr := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT import_row"); rollbackErr != nil {
				return Result{}, rollbackErr
			}
		}
		if _, err := tx.ExecContext(ctx, "RELEASE SAVEPOINT import_row"); err != nil {
			return Result{}, err
		}
		im.failed(err, firstLine+i, &result)
	}
	return result, nil
}

func (im Importer) failed(err error, line int, result *Result) {
	if err == nil {
		return
	}
	result.Failed++
	message := err.Error()
	var abort api.Abort
	if errors.As(err, &abort) {
		message = abort.Reason
	}
	result.Problems = append(result.Problems, Problem{Line: line, Outcome: "failed", Message: message})
}

func (im Importer) check(mapping Mapping) error {
	if len(mapping.Columns) == 0 {
		return api.Fail(http.StatusBadRequest, "Map at least one column to a field")
	}
	allowed := map[string]bool{RecordID: true}
	for _, field := range writable(im.Schema) {
		allowed[field.APIName] = true
	}
	mapped := map[string]bool{}
	for index, name := range mapping.Columns {
		if index < 0 {
			return api.Fail(http.StatusBadRequest, "Column numbers start at 0")
		}
		if !allowed[name] {
			return api.Fail(http.StatusBadRequest, name+" is not a field you can import into")
		}
		if mapped[name] {
			return api.Fail(http.StatusBadRequest, name+" is mapped from more than one column")
		}
		mapped[name] = true
	}
	if mapping.MatchField != nil {
		if *mapping.MatchField == RecordID {
			return api.BadRequest("A column of IDs matches its records by itself: choose a field to match on, or none")
		}
		if !mapped[*mapping.MatchField] {
			return api.Fail(http.StatusBadRequest, "The match field must be one of the mapped columns")
		}
		if field, _ := im.Schema.Field(*mapping.MatchField); field.Encrypted {
			return api.BadRequest("'%s' is encrypted, so records cannot be matched on it", field.Label)
		}
	}
	return nil
}

// row creates or updates the record one row describes.
func (im Importer) row(ctx context.Context, q sqlq.Querier, row []string, mapping Mapping, result *Result) error {
	blank := true
	for _, cell := range row {
		blank = blank && strings.TrimSpace(cell) == ""
	}
	if blank {
		result.Skipped++
		return nil
	}
	input := meta.Data{}
	id := ""
	for index, name := range mapping.Columns {
		field, _ := im.Schema.Field(name)
		raw := ""
		if index < len(row) {
			raw = strings.TrimSpace(row[index])
		}
		if name == RecordID {
			id = raw
			continue
		}
		if raw == "" {
			input[name] = nil
			continue
		}
		value, err := im.value(ctx, q, raw, field)
		if err != nil {
			return err
		}
		input[name] = value
	}
	if id != "" {
		existing, err := im.byID(ctx, q, id)
		if err != nil {
			return err
		}
		if err := im.Service.UpdateIn(ctx, q, im.Schema, existing, input, nil); err != nil {
			return err
		}
		result.Updated++
		return nil
	}
	if mapping.MatchField != nil {
		existing, err := im.match(ctx, q, *mapping.MatchField, input[*mapping.MatchField])
		if err != nil {
			return err
		}
		if existing != "" {
			if err := im.Service.UpdateIn(ctx, q, im.Schema, existing, input, nil); err != nil {
				return err
			}
			result.Updated++
			return nil
		}
	}
	// A file can hold both halves of a relationship: the first half's save
	// made the second as its other side, so the second line fills that in
	// rather than being refused as the same relationship twice. Its blank
	// cells leave what the first line gave.
	same, err := im.Service.SameRelationship(ctx, q, im.Schema, input)
	if err != nil {
		return err
	}
	if same != "" {
		given := meta.Data{}
		for key, value := range input {
			if value != nil {
				given[key] = value
			}
		}
		if err := im.Service.UpdateIn(ctx, q, im.Schema, same, given, nil); err != nil {
			return err
		}
		result.Updated++
		return nil
	}
	if _, err := im.Service.CreateIn(ctx, q, im.Schema, input, nil); err != nil {
		return err
	}
	result.Created++
	return nil
}

// value is a cell as a field takes it. Multi-selects are split on
// semicolons. A lookup cell holds an id or, as a spreadsheet usually does,
// the record's name; an ambiguous name is an error, never a guess.
func (im Importer) value(ctx context.Context, q sqlq.Querier, raw string, field meta.FieldDef) (any, error) {
	switch {
	case field.Type == meta.TypeMultipicklist:
		var values []any
		for _, part := range strings.Split(raw, ";") {
			if part = strings.TrimSpace(part); part != "" {
				values = append(values, part)
			}
		}
		return values, nil
	case field.Type != meta.TypeReference || field.ReferenceTo == nil:
		return raw, nil
	}
	if id, err := uuid.Parse(raw); err == nil {
		return strings.ToUpper(id.String()), nil
	}
	schemas, err := im.Service.Schemas(ctx)
	if err != nil {
		return nil, err
	}
	target, ok := schemas[*field.ReferenceTo]
	if !ok {
		return nil, api.Fail(http.StatusBadRequest, field.Label+": the object it looks up is not available")
	}
	name, _ := target.Field(target.NameField)
	if name.IsComputed() || name.Encrypted {
		return nil, api.BadRequest("%s: %s records can only be given by id", field.Label, target.Label)
	}
	ids, err := im.find(ctx, q, target, target.NameField, raw)
	if err != nil {
		return nil, err
	}
	switch len(ids) {
	case 0:
		return nil, api.BadRequest("%s: no %s named %q", field.Label, target.Label, raw)
	case 1:
		return ids[0], nil
	}
	return nil, api.BadRequest("%s: more than one %s is named %q", field.Label, target.Label, raw)
}

// match is the record a row updates, if exactly one has its value. More
// than one is a failure: picking one silently is how imports corrupt data.
func (im Importer) match(ctx context.Context, q sqlq.Querier, field string, value any) (string, error) {
	if meta.IsBlank(value) {
		return "", nil
	}
	ids, err := im.find(ctx, q, im.Schema, field, value)
	if err != nil || len(ids) == 0 {
		return "", err
	}
	if len(ids) > 1 {
		label := field
		if f, ok := im.Schema.Field(field); ok {
			label = f.Label
		}
		return "", api.Fail(http.StatusConflict, fmt.Sprintf("%s %q matches more than one record", label, meta.DisplayString(value)))
	}
	return ids[0], nil
}

// byID is the live record of this object a row's ID names. An ID that names
// nothing here is a failure, not a new record: the app gives out IDs, so a
// row can't choose its own, and a typo must not quietly add a duplicate.
func (im Importer) byID(ctx context.Context, q sqlq.Querier, raw string) (string, error) {
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return "", api.BadRequest("%q isn't a record ID", raw)
	}
	id := strings.ToUpper(parsed.String())
	ids, err := sqlq.List(ctx, q, db.ScanID, sqlq.Q("SELECT id FROM records WHERE object_api_name = ", sqlq.Arg(im.Schema.APIName),
		" AND id = ", sqlq.Arg(id), " AND deleted_at IS NULL"))
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "", api.Fail(http.StatusNotFound, fmt.Sprintf("No %s has the ID %s. It may have been deleted, or belong to another object", im.Schema.Label, id))
	}
	return ids[0], nil
}

// find is up to two live records of the object whose field equals value,
// read on the import's own transaction so a dry run sees its earlier rows.
func (im Importer) find(ctx context.Context, q sqlq.Querier, schema meta.ObjectSchema, field string, value any) ([]string, error) {
	clause, err := records.Query{Schema: schema, Dialect: records.Dialect{Flavor: im.Service.DB.Flavor}}.
		Clause(meta.ViewFilter{Field: field, Op: meta.OpEq, Value: value})
	if err != nil {
		return nil, err
	}
	return sqlq.List(ctx, q, db.ScanID, sqlq.Q("SELECT id FROM records WHERE object_api_name = ", sqlq.Arg(schema.APIName),
		" AND deleted_at IS NULL AND ", clause, " LIMIT 2"))
}
