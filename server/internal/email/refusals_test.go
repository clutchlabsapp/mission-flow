package email

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMoreAccountsAndMessagesAreRefused(t *testing.T) {
	account := smtpAccount()
	account.Name = " "
	if err := account.Check(); err == nil || !strings.Contains(err.Error(), "a name") {
		t.Errorf("no name: %v", err)
	}
	account = smtpAccount()
	account.Provider = ""
	if err := account.Check(); err == nil || !strings.Contains(err.Error(), "a provider") {
		t.Errorf("no provider: %v", err)
	}
	account = smtpAccount()
	account.Settings.Port = 70000
	if err := account.Check(); err == nil || !strings.Contains(err.Error(), "port") {
		t.Errorf("port: %v", err)
	}
	for want, m := range map[string][2]string{
		"subject is too long": {strings.Repeat("x", MaxSubject+1), "Hi"},
		"message is too long": {"Hi", strings.Repeat("x", MaxBody+1)},
	} {
		if err := CheckMessage("a@example.org", m[0], m[1]); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
	cause := errors.New("refused")
	if err := (PermanentError{cause}); err.Error() != "refused" || !errors.Is(err, cause) {
		t.Errorf("%v hides its cause", err)
	}
}

func TestAMessageWithNoUsableAccountIsNotRetried(t *testing.T) {
	sender := &fakeSender{}
	w, account, _ := worker(t, sender)
	ctx := context.Background()
	id, gone := account.ID, "00000000-0000-0000-0000-0000000000FF"
	notReady := account
	notReady.Provider, notReady.Secret = SendGrid, ""
	for want, c := range map[string]struct {
		id       *string
		accounts map[string]*Account
	}{
		"has been deleted":  {nil, map[string]*Account{}},
		"has been deleted ": {&gone, map[string]*Account{}},
		"is missing its":    {&id, map[string]*Account{id: &notReady}},
	} {
		m := message()
		m.AccountID = c.id
		err := w.deliver(ctx, m, c.accounts)
		var permanent PermanentError
		if !errors.As(err, &permanent) || !strings.Contains(err.Error(), strings.TrimSpace(want)) {
			t.Errorf("%s: %v", want, err)
		}
	}
	if len(sender.sent) != 0 {
		t.Errorf("sent %d", len(sender.sent))
	}
}
