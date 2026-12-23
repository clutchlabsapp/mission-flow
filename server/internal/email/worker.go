package email

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// RetryDelays are the waits before each try after a failed one. A message
// that fails once more after the last is given up on.
var RetryDelays = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour}

// batchSize is how many due messages one pass takes.
const batchSize = 20

// Worker sends what is due in the outbox, in the background.
type Worker struct {
	Accounts Store
	Outbox   Outbox
	Sender   Sender
	Log      *slog.Logger
	// Now is the clock, for tests.
	Now func() time.Time
	// OnSent, when set, runs after each message is sent and marked sent,
	// such as to log it on the person it went to.
	OnSent func(ctx context.Context, m Message)

	// Fill, when set, finishes a message as it is sent, with what the outbox
	// must not hold, such as a code to reset a password. Each try is filled
	// afresh.
	Fill func(ctx context.Context, m Message) (Message, error)

	// OnQueued asks for a send soon; the scheduler sets it.
	OnQueued func()
}

// NewWorker is a worker ready to Run.
func NewWorker(accounts Store, sender Sender, log *slog.Logger) *Worker {
	return &Worker{Accounts: accounts, Outbox: Outbox{DB: accounts.DB}, Sender: sender, Log: log, Now: time.Now}
}

// Wake asks for the outbox to be sent soon rather than at the next
// scheduled time: something was just queued.
func (w *Worker) Wake() {
	if w != nil && w.OnQueued != nil {
		w.OnQueued()
	}
}

// Recover puts back messages left mid-send, by a server that stopped or
// a result that couldn't be saved.
func (w *Worker) Recover(ctx context.Context) {
	if n, err := w.Outbox.Recover(ctx, w.Now().Add(-10*time.Minute)); err != nil {
		w.Log.Warn("could not requeue interrupted email", "error", err)
	} else if n > 0 {
		w.Log.Warn("requeued email left mid-send; it may arrive twice", "count", n)
	}
}

// Send sends every due message, a batch at a time. The scheduler runs it.
func (w *Worker) Send(ctx context.Context) error {
	// Nothing else sends, so a message still marked as being sent is one
	// whose result couldn't be saved.
	w.Recover(ctx)
	for ctx.Err() == nil {
		n, err := w.send(ctx)
		if err != nil || n < batchSize {
			return err
		}
	}
	return nil
}

// RunOnce sends one batch of due messages, and says how many it took.
func (w *Worker) RunOnce(ctx context.Context) int {
	n, err := w.send(ctx)
	if err != nil {
		w.Log.Warn("could not read the email outbox", "error", err)
	}
	return n
}

func (w *Worker) send(ctx context.Context) (int, error) {
	due, err := w.Outbox.Due(ctx, w.Now(), batchSize)
	if err != nil {
		return 0, err
	}
	accounts := map[string]*Account{}
	for _, m := range due {
		if ctx.Err() != nil {
			break
		}
		claimed, err := w.Outbox.Claim(ctx, m.ID, w.Now())
		if err != nil {
			return 0, err
		}
		if !claimed {
			continue
		}
		m.Attempts++
		err = w.deliver(ctx, m, accounts)
		w.record(ctx, m, err)
	}
	return len(due), nil
}

func (w *Worker) deliver(ctx context.Context, m Message, accounts map[string]*Account) error {
	if m.AccountID == nil {
		return PermanentError{errors.New("the account it was sent from has been deleted")}
	}
	account, seen := accounts[*m.AccountID]
	if !seen {
		var err error
		if account, err = w.Accounts.Account(ctx, *m.AccountID); err != nil {
			return err
		}
		accounts[*m.AccountID] = account
	}
	switch {
	case account == nil:
		return PermanentError{errors.New("the account it was sent from has been deleted")}
	case !account.IsActive:
		return PermanentError{errors.New("the account " + account.Name + " is switched off")}
	case !account.IsReady():
		return PermanentError{errors.New("the account " + account.Name + " is missing its password, key or sign-in")}
	}
	attachments, err := w.Outbox.Attachments(ctx, m.ID)
	if err != nil {
		return err
	}
	m.Attachments = attachments
	if w.Fill != nil {
		if m, err = w.Fill(ctx, m); err != nil {
			return err
		}
	}
	return w.Sender.Send(ctx, *account, m)
}

// record notes how an attempt went: sent, queued to try again later, or
// failed for good.
func (w *Worker) record(ctx context.Context, m Message, sendErr error) {
	now := w.Now()
	if sendErr == nil {
		if err := w.Outbox.MarkSent(ctx, m.ID, now); err != nil {
			w.Log.Error("email sent but not marked sent; it may go again", "message", m.ID, "error", err)
			return
		}
		if w.OnSent != nil {
			m.Status, m.SentAt = Sent, &now
			w.OnSent(ctx, m)
		}
		return
	}
	var retryAt *time.Time
	var permanent PermanentError
	if !errors.As(sendErr, &permanent) && m.Attempts <= len(RetryDelays) {
		at := now.Add(RetryDelays[m.Attempts-1])
		retryAt = &at
	}
	w.Log.Warn("email not sent", "message", m.ID, "to", m.ToAddress, "attempt", m.Attempts,
		"willRetry", retryAt != nil, "error", sendErr)
	if err := w.Outbox.MarkFailed(ctx, m.ID, sendErr.Error(), retryAt, now); err != nil {
		w.Log.Error("could not record a failed email", "message", m.ID, "error", err)
	}
}
