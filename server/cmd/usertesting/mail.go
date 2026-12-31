package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/email"
)

// caught is MAIL_CATCHER's sender: each message, as it would have gone out,
// is written to the folder as <time>-<id>.json instead of being sent, so a
// test can read what a person would find in their inbox, such as the code
// in a password reset. The app's own log leaves that code out, rightly.
type caught struct{ folder string }

// A sent message, as a test reads it.
type letter struct {
	Account string   `json:"account"`
	From    string   `json:"from"`
	To      string   `json:"to"`
	Cc      []string `json:"cc,omitempty"`
	Bcc     []string `json:"bcc,omitempty"`
	Subject string   `json:"subject"`
	Body    string   `json:"body"`
}

func (c caught) Send(_ context.Context, account email.Account, m email.Message) error {
	if err := os.MkdirAll(c.folder, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(letter{Account: account.Name, From: m.FromAddress, To: m.ToAddress, Cc: m.Cc, Bcc: m.Bcc, Subject: m.Subject, Body: m.Body}, "", "  ")
	if err != nil {
		return err
	}
	name := filepath.Join(c.folder, time.Now().UTC().Format("20060102T150405.000000000")+"-"+m.ID+".json")
	// Written whole, then named, so a test never reads half a message.
	if err := os.WriteFile(name+".part", data, 0o600); err != nil {
		return err
	}
	return os.Rename(name+".part", name)
}
