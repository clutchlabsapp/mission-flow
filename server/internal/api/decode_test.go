package api

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

type picky struct{}

func (*picky) UnmarshalJSON([]byte) error { return errors.New("internal detail: table users") }

func TestDecodeDoesNotEchoInternalErrors(t *testing.T) {
	var target struct {
		Value picky `json:"value"`
	}
	for _, decode := range []func() error{
		func() error {
			return Decode(httptest.NewRequest("POST", "/", strings.NewReader(`{"value":1}`)), &target)
		},
		func() error {
			return DecodeRequired(httptest.NewRequest("POST", "/", strings.NewReader(`{"value":1}`)), &target, "value")
		},
	} {
		err := decode()
		if err == nil || strings.Contains(err.Error(), "internal detail") {
			t.Errorf("err = %v", err)
		}
	}
}
