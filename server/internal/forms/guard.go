package forms

import "net/http"

// Guard decides whether a submission comes from a person rather than a
// script, such as by checking a CAPTCHA answer. Check is the answer the
// page sent, if any. None is set today; one can be added without changing
// the submit route.
type Guard interface {
	Allow(r *http.Request, form Form, check string) error
}
