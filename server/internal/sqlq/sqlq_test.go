package sqlq

import (
	"reflect"
	"testing"
)

func TestBuildNumbersPlaceholdersAcrossPieces(t *testing.T) {
	where := Join(" AND ", []Frag{
		Text("a = ?", 1),
		Q("(", Text("b = ? OR c = ?", "x", "y"), ")"),
		Text("d = '?'"),
	})
	sql, args := Q("SELECT * FROM t WHERE ", where, " LIMIT ", Arg(10)).Build()
	if want := "SELECT * FROM t WHERE a = $1 AND (b = $2 OR c = $3) AND d = '?' LIMIT $4"; sql != want {
		t.Fatalf("sql = %q", sql)
	}
	if !reflect.DeepEqual(args, []any{1, "x", "y", 10}) {
		t.Fatalf("args = %v", args)
	}
}

func TestBuildCountsPastNine(t *testing.T) {
	var frags []Frag
	for i := 0; i < 12; i++ {
		frags = append(frags, Arg(i))
	}
	sql, _ := Join(",", frags).Build()
	if want := "$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12"; sql != want {
		t.Fatalf("sql = %q", sql)
	}
}
