package api

import (
	"math"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnAnswerThatCannotBeWrittenIsAnError(t *testing.T) {
	w := httptest.NewRecorder()
	WriteJSON(w, 200, map[string]any{"total": math.Inf(1)})
	if w.Code != 500 || !strings.Contains(w.Body.String(), genericReason) {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}
