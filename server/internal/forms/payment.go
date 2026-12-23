package forms

import (
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
)

// Payment asks each person who fills the form in to pay, through a plugin
// that takes payments. The amount is fixed, or the answer to a number or
// currency question, or a calculation shown as money, within limits. MissionFlow works the amount out
// itself; the page never sends one.
type Payment struct {
	PluginID string `json:"pluginId"`
	Currency string `json:"currency"`
	// Amount is a fixed amount; AmountQuestion a question whose answer is
	// the amount. A form uses one.
	Amount         string `json:"amount,omitempty"`
	AmountQuestion string `json:"amountQuestion,omitempty"`
	// Minimum and Maximum bound an answered amount.
	Minimum string `json:"minimum,omitempty"`
	Maximum string `json:"maximum,omitempty"`
	// Description is what the payer sees on the checkout page.
	Description string `json:"description"`
}

// MaxPaymentDescription keeps descriptions within what processors take.
const MaxPaymentDescription = 120

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// checkPayment: a payment names its plugin and currency, and has one way
// to its amount.
func checkPayment(d Definition) error {
	p := d.Payment
	if p == nil {
		return nil
	}
	if strings.TrimSpace(p.PluginID) == "" {
		return api.BadRequest("Choose the plugin that takes the payment")
	}
	if !currencyPattern.MatchString(p.Currency) {
		return api.BadRequest("Choose the payment's currency, such as USD")
	}
	description := strings.TrimSpace(p.Description)
	if description == "" || strings.ContainsAny(description, "\r\n") || len([]rune(description)) > MaxPaymentDescription {
		return api.BadRequest("Describe the payment in one line of up to %d characters, such as Gala ticket", MaxPaymentDescription)
	}
	switch {
	case p.Amount != "" && p.AmountQuestion != "":
		return api.BadRequest("A payment's amount is fixed or comes from a question, not both")
	case p.Amount != "":
		if _, err := actions.Amount(p.Amount); err != nil {
			return api.BadRequest("The payment's amount: %s", err)
		}
		if p.Minimum != "" || p.Maximum != "" {
			return api.BadRequest("Only an amount from a question has a minimum and maximum")
		}
		return nil
	case p.AmountQuestion != "":
		q, ok := d.Question(p.AmountQuestion)
		if !ok || !givesAmount(q.FieldDef) {
			return api.BadRequest("Choose the number or currency question, or the calculation shown as money, that the payment's amount comes from")
		}
	default:
		return api.BadRequest("Give the payment a fixed amount, or choose the question it comes from")
	}
	for _, limit := range []string{p.Minimum, p.Maximum} {
		if limit == "" {
			continue
		}
		if _, err := actions.Amount(limit); err != nil {
			return api.BadRequest("The payment's limit: %s", err)
		}
	}
	if p.Minimum != "" && p.Maximum != "" {
		if n, _ := actions.CompareAmounts(p.Minimum, p.Maximum); n > 0 {
			return api.BadRequest("The payment's minimum is more than its maximum")
		}
	}
	return nil
}

// givesAmount is whether a payment's amount can come from the question: a
// number or money someone enters, or a calculation shown as money.
func givesAmount(field meta.FieldDef) bool {
	if IsCalculated(field) {
		return field.FormulaReturnType != nil && *field.FormulaReturnType == meta.TypeCurrency
	}
	return field.Type == meta.TypeNumber || field.Type == meta.TypeCurrency
}

// PaymentAmount is what someone pays for their answers, or a message on the
// amount question when their answer can't be paid. data is what Answers
// returned, so a calculated amount is the server's own. It is empty when
// there is nothing to pay: a calculation came to zero, and the form sets no
// minimum.
func (d Definition) PaymentAmount(data meta.Data) (string, error) {
	p := *d.Payment
	if p.AmountQuestion == "" {
		return actions.Amount(p.Amount)
	}
	field := p.AmountQuestion
	refuse := func(message string) error {
		return api.ValidationFailure{Errors: []api.FieldError{{Field: &field, Message: message}}}
	}
	// Nobody typed a calculated amount, so its messages don't ask them to
	// enter another, and a part of a cent is rounded rather than refused.
	q, _ := d.Question(p.AmountQuestion)
	calculated := IsCalculated(q.FieldDef)
	blank, bad, decimals := "Enter the amount to pay", "Enter an amount more than zero, with at most two decimals", -1
	if calculated {
		blank = "The amount to pay can't be worked out yet. Check your other answers"
		bad, decimals = "The amount to pay can't be less than zero. Check your other answers", 2
	}
	var text string
	switch v := data[p.AmountQuestion].(type) {
	case nil:
		return "", refuse(blank)
	case float64:
		text = strconv.FormatFloat(v, 'f', decimals, 64)
	case string:
		text = v
	default:
		text = fmt.Sprint(v)
	}
	if n, isNumber := data[p.AmountQuestion].(float64); calculated && isNumber && math.Abs(n) < 0.005 {
		if p.Minimum != "" {
			return "", refuse("The least you can pay is " + p.Minimum)
		}
		return "", nil
	}
	amount, err := actions.Amount(text)
	if err != nil {
		return "", refuse(bad)
	}
	if n, _ := actions.CompareAmounts(amount, p.Minimum); p.Minimum != "" && n < 0 {
		return "", refuse("The least you can pay is " + p.Minimum)
	}
	if n, _ := actions.CompareAmounts(amount, p.Maximum); p.Maximum != "" && n > 0 {
		return "", refuse("The most you can pay is " + p.Maximum)
	}
	return amount, nil
}

// ErrPaymentPlugin is a form whose payment plugin is gone.
var ErrPaymentPlugin = api.Fail(http.StatusConflict, "This form takes payments, but its payment plugin isn't installed")
