package formula

import "testing"

func TestRenamingLeavesTheRestOfAFormulaAlone(t *testing.T) {
	rename := func(name string) string {
		if name == "sum" {
			return "total"
		}
		return name
	}
	for source, want := range map[string]string{
		`sum * 2`:                      `total * 2`,
		`SUM(rows.sum) + sum`:          `SUM(rows.sum) + total`,
		`sum(sum)`:                     `sum(total)`,
		`"sum" & sum & 'it''s sum'`:    `"sum" & total & 'it''s sum'`,
		`IF( sum>1 , TRUE , sum_2 )`:   `IF( total>1 , TRUE , sum_2 )`,
		`"é" & sum`:                    `"é" & total`,
		`not sum and $User.name = sum`: `not total and $User.name = total`,
		`sum + "never closed`:          `sum + "never closed`,
		``:                             ``,
	} {
		if got := Rename(source, rename); got != want {
			t.Errorf("%s became %s, not %s", source, got, want)
		}
	}
	if !ReadsAsWord("And") || ReadsAsWord("android") {
		t.Error("mistook a word")
	}
}
