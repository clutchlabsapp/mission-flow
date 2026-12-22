package forms

import (
	"strings"
	"testing"

	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

func withAmount(t *testing.T) Form {
	t.Helper()
	f := sample(t)
	gift := f.Definition.Sections[0].Fields[0]
	gift.APIName, gift.Label, gift.Type, gift.Unique, gift.Required = "gift", "Gift", meta.TypeCurrency, false, false
	f.Definition.Sections[0].Fields = append(f.Definition.Sections[0].Fields, gift)
	return f
}

func TestAPaymentIsCheckedWhenTheFormIsSaved(t *testing.T) {
	cases := []struct {
		payment Payment
		want    string
	}{
		{Payment{PluginID: "shop", Currency: "USD", Amount: "25", Description: "Gala ticket"}, ""},
		{Payment{PluginID: "shop", Currency: "USD", AmountQuestion: "gift", Minimum: "5", Maximum: "500", Description: "Gift"}, ""},
		{Payment{Currency: "USD", Amount: "25", Description: "x"}, "Choose the plugin"},
		{Payment{PluginID: "shop", Currency: "usd", Amount: "25", Description: "x"}, "currency"},
		{Payment{PluginID: "shop", Currency: "USD", Amount: "25", Description: "two\nlines"}, "one line"},
		{Payment{PluginID: "shop", Currency: "USD", Amount: "0", Description: "x"}, "more than zero"},
		{Payment{PluginID: "shop", Currency: "USD", Amount: "25", AmountQuestion: "gift", Description: "x"}, "not both"},
		{Payment{PluginID: "shop", Currency: "USD", Description: "x"}, "fixed amount"},
		{Payment{PluginID: "shop", Currency: "USD", AmountQuestion: "name", Description: "x"}, "number or currency question"},
		{Payment{PluginID: "shop", Currency: "USD", AmountQuestion: "gift", Minimum: "50", Maximum: "5", Description: "x"}, "minimum is more"},
		{Payment{PluginID: "shop", Currency: "USD", Amount: "25", Minimum: "5", Description: "x"}, "Only an amount from a question"},
	}
	for _, c := range cases {
		f := withAmount(t)
		payment := c.payment
		f.Definition.Payment = &payment
		got := reason(Validate(f))
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%+v: got %q, want %q", c.payment, got, c.want)
		}
	}
}

func TestTheAmountComesFromTheAnswerWithinLimits(t *testing.T) {
	d := withAmount(t).Definition
	d.Payment = &Payment{AmountQuestion: "gift", Minimum: "5", Maximum: "500"}
	cases := map[any]string{
		25.5:       "25.50",
		"100":      "100.00",
		nil:        "Enter the amount",
		2.0:        "least you can pay is 5",
		501.0:      "most you can pay is 500",
		10.555:     "at most two decimals",
		"-10":      "more than zero",
		"lots":     "more than zero",
		500.0:      "500.00",
		float64(5): "5.00",
	}
	for answer, want := range cases {
		got, err := d.PaymentAmount(meta.Data{"gift": answer})
		if err != nil {
			got = reason(err)
		}
		if !strings.Contains(got, want) {
			t.Errorf("%v: got %q, want %q", answer, got, want)
		}
	}
	d.Payment = &Payment{Amount: "25"}
	if got, err := d.PaymentAmount(meta.Data{"gift": 1000.0}); err != nil || got != "25.00" {
		t.Errorf("fixed: %q %v", got, err)
	}
}

func TestTheAmountCanBeACalculation(t *testing.T) {
	f := withAmount(t)
	fields := &f.Definition.Sections[0].Fields
	money, source := meta.TypeCurrency, "gift * 1.03"
	total := Question{FieldDef: meta.FieldDef{APIName: "total", Label: "Total", Type: meta.TypeFormula, Formula: &source, FormulaReturnType: &money}}
	*fields = append(*fields, total)
	f.Definition.Payment = &Payment{PluginID: "shop", Currency: "USD", AmountQuestion: "total", Minimum: "5", Description: "Tickets"}
	if err := Validate(f); err != nil {
		t.Fatal(err)
	}
	// Only the server's own working out counts, not a total sent with the form.
	for gift, want := range map[any]string{10.55: "10.87", nil: "least you can pay is 5", 0.0: "least you can pay is 5", 1.0: "least you can pay is 5"} {
		data := Calculate(f.Definition, map[string]any{"gift": gift, "total": 1.0}, nil)
		got, err := f.Definition.PaymentAmount(data)
		if err != nil {
			got = reason(err)
		}
		if !strings.Contains(got, want) {
			t.Errorf("%v: got %q, want %q", gift, got, want)
		}
	}
	// With no minimum, a total of zero is nothing to pay; one below is wrong.
	f.Definition.Payment.Minimum = ""
	for total, want := range map[float64]string{0: "", 0.004: "", -5: "less than zero"} {
		got, err := f.Definition.PaymentAmount(meta.Data{"total": total})
		if err != nil {
			got = reason(err)
		}
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("a total of %v: got %q, want %q", total, got, want)
		}
	}
	if _, err := f.Definition.PaymentAmount(meta.Data{"gift": 0.0}); !strings.Contains(reason(err), "worked out yet") {
		t.Errorf("a calculation that failed: %v", err)
	}
	// A calculation shown as anything else is not an amount.
	percent := meta.TypePercent
	for _, kind := range []*meta.FieldType{nil, &percent} {
		(*fields)[len(*fields)-1].FormulaReturnType = kind
		if got := reason(Validate(f)); !strings.Contains(got, "shown as money") {
			t.Errorf("shown as %v: %q", kind, got)
		}
	}
}
