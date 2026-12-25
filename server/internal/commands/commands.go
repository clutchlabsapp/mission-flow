// Package commands holds the maintenance commands: migrate, seed, reindex,
// rekey, reset-mfa and reset-password. Each opens the database as serve does, does one job,
// and exits.
package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/crypto/bcrypt"

	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/forms"
	"github.com/clutchlabsapp/mission-flow/server/internal/mfa"
	"github.com/clutchlabsapp/mission-flow/server/internal/objects"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
	"github.com/clutchlabsapp/mission-flow/server/internal/seed"
	"github.com/clutchlabsapp/mission-flow/server/internal/serve"
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
	"github.com/clutchlabsapp/mission-flow/server/internal/store"
)

// Names are the commands this package answers, with what each does.
var Names = map[string]string{
	"migrate": "Brings the database tables up to date",
	"seed":    "Adds the starter schema, profiles and an administrator, where missing",
	"reindex": "Rebuilds per-field indexes and the search index",
	"rekey":   "Re-encrypts every encrypted field with the current ENCRYPTION_KEY",
	"reset-mfa": "Turns off one person's two-step sign-in, for someone locked out: " +
		"reset-mfa --email someone@example.org",
	"reset-password": "Gives one person a new password, shown once, for someone locked out: " +
		"reset-password --email someone@example.org",
}

// Run carries out one command and returns the process exit code.
func Run(name string, args []string) int { return RunWith(name, args, os.Getenv) }

// RunWith is Run with the settings read through getenv, so the desktop app's
// command line can hand over the desktop's own.
func RunWith(name string, args []string, getenv func(string) string) int {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := run(ctx, name, args, getenv, log)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		var reason startup.Error
		if errors.As(err, &reason) {
			log.Error(reason.Error())
		} else {
			log.Error(name+" failed", "error", err)
		}
		return 1
	}
	return 0
}

func run(ctx context.Context, name string, args []string, getenv func(string) string, log *slog.Logger) error {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	admin := seed.AdminFromEnvironment(getenv)
	var ifUnseeded bool
	var person string
	if name == "reset-mfa" || name == "reset-password" {
		flags.StringVar(&person, "email", "", "the email of the person to reset")
	}
	if name == "seed" {
		flags.StringVar(&admin.Email, "email", admin.Email, "administrator email")
		flags.StringVar(&admin.Password, "password", admin.Password, "administrator password")
		flags.BoolVar(&ifUnseeded, "if-unseeded", false, "do nothing when the database already has a user")
	}
	flags.SetOutput(os.Stderr)
	flags.Usage = func() { fmt.Fprintf(os.Stderr, "%s: %s\n", name, Names[name]); flags.PrintDefaults() }
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	prepared, err := serve.PrepareFrom(ctx, log, getenv)
	if err != nil {
		return err
	}
	defer prepared.DB.Close()
	switch name {
	case "migrate":
		return nil
	case "seed":
		_, err := (seed.Seeder{DB: prepared.DB, Cipher: prepared.Cipher, Log: log}).Run(ctx, admin, ifUnseeded)
		return err
	case "reindex":
		return reindex(ctx, prepared, log)
	case "rekey":
		return rekey(ctx, prepared, log)
	case "reset-mfa":
		return resetMFA(ctx, prepared, person, log)
	case "reset-password":
		return resetPassword(ctx, prepared, person, os.Stdout, log)
	}
	return fmt.Errorf("unknown command %q", name)
}

func reindex(ctx context.Context, p *serve.Prepared, log *slog.Logger) error {
	admin := objects.Admin{DB: p.DB, Cipher: p.Cipher, Log: log}
	for _, schema := range p.Schemas {
		report, err := admin.Reindex(ctx, schema.APIName)
		if err != nil {
			return err
		}
		if err := (records.SearchIndex{Flavor: p.DB.Flavor}).Rebuild(ctx, p.DB.Write, schema); err != nil {
			return err
		}
		log.Info("reindexed", "object", schema.APIName, "created", len(report.Created),
			"dropped", len(report.Dropped), "unchanged", len(report.Unchanged), "failed", len(report.Failed))
	}
	return nil
}

func rekey(ctx context.Context, p *serve.Prepared, log *slog.Logger) error {
	if !p.Cipher.IsConfigured() {
		return startup.Error("Set ENCRYPTION_KEY to the new key, and the old key as ENCRYPTION_KEY_PREVIOUS, first.")
	}
	var changed int
	// The key check moves to the new key with everything else, so startup no
	// longer needs the old one.
	err := p.DB.InTx(ctx, func(d *db.DB) error {
		var err error
		if changed, err = rekeyAll(ctx, d, p); err != nil {
			return err
		}
		return p.Cipher.WriteCheck(ctx, d)
	})
	if err != nil {
		return err
	}
	log.Warn(fmt.Sprintf("re-encrypted %d stored row(s) with the current key; ENCRYPTION_KEY_PREVIOUS can now be removed", changed))
	return nil
}

// rekeyAll seals every stored secret again under the current key, and counts
// the rows changed.
func rekeyAll(ctx context.Context, d *db.DB, p *serve.Prepared) (int, error) {
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	all, err := forms.List(ctx, d)
	if err != nil {
		return 0, err
	}
	changed, err := (objects.Encryption{DB: tx, Flavor: d.Flavor, Cipher: p.Cipher}).Rekey(ctx, p.Schemas)
	if err != nil {
		return 0, err
	}
	for _, rekey := range []func(context.Context, *db.Tx, *db.DB, *cipher.Cipher) (int, error){
		func(ctx context.Context, tx *db.Tx, d *db.DB, c *cipher.Cipher) (int, error) {
			return forms.Rekey(ctx, tx, d, c, all)
		},
		email.Rekey, mfa.Rekey, connections.Rekey,
	} {
		n, err := rekey(ctx, tx, d, p.Cipher)
		if err != nil {
			return 0, err
		}
		changed += n
	}
	return changed, tx.Commit()
}

// resetMFA turns off one person's two-step sign-in and signs them out: the
// way back in for someone who lost their phone and recovery codes, when no
// other administrator can reset it in the app. Their profile, if it requires
// two-step sign-in, has them set it up again when they next sign in.
func resetMFA(ctx context.Context, p *serve.Prepared, email string, log *slog.Logger) error {
	user, err := named(ctx, p, "reset-mfa", email)
	if err != nil {
		return err
	}
	err = p.DB.InTx(ctx, func(d *db.DB) error {
		if err := store.ResetMFA(ctx, d, user.ID); err != nil {
			return err
		}
		return store.DeleteUserSessions(ctx, d, user.ID)
	})
	if err != nil {
		return err
	}
	entry := store.AuditEntry{Action: store.AuditMFAReset, TargetType: ptr("user"), TargetID: &user.ID,
		Detail: map[string]any{"email": user.Email, "from": "command line"}}
	if err := store.WriteAudit(ctx, p.DB, entry); err != nil {
		log.Warn("could not write the audit log", "error", err)
	}
	log.Info("two-step sign-in turned off; they are signed out", "email", user.Email)
	return nil
}

// named is the person a command was given by email.
func named(ctx context.Context, p *serve.Prepared, command, email string) (*store.User, error) {
	if strings.TrimSpace(email) == "" {
		return nil, startup.Error("Name the person: " + command + " --email someone@example.org")
	}
	user, err := store.UserByEmail(ctx, p.DB, strings.TrimSpace(email))
	if err == nil && (user == nil || user.IsPluginUser()) {
		err = startup.Error("No one signs in as " + email)
	}
	return user, err
}

// resetPassword gives one person a new password and signs them out: the way
// back in when no administrator can sign in to set one. The password is
// written to out, once, and nowhere else. Two-step sign-in stays on.
func resetPassword(ctx context.Context, p *serve.Prepared, email string, out io.Writer, log *slog.Logger) error {
	user, err := named(ctx, p, "reset-password", email)
	if err != nil {
		return err
	}
	password := auth.NewPassword()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	err = p.DB.InTx(ctx, func(d *db.DB) error {
		if err := store.SetTemporaryPassword(ctx, d, user.ID, string(hash)); err != nil {
			return err
		}
		return store.DeleteUserSessions(ctx, d, user.ID)
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "New password for %s: %s\nIt is shown only now, and works for 48 hours. Sign in with it, then change it in My account.\n", user.Email, password)
	entry := store.AuditEntry{Action: store.AuditPasswordReplaced, TargetType: ptr("user"), TargetID: &user.ID,
		Detail: map[string]any{"email": user.Email, "from": "command line"}}
	if err := store.WriteAudit(ctx, p.DB, entry); err != nil {
		log.Warn("could not write the audit log", "error", err)
	}
	if !user.IsActive {
		log.Warn("this account is turned off, so they still can't sign in until an administrator turns it on", "email", user.Email)
	}
	return nil
}

func ptr(s string) *string { return &s }
