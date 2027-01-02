// Package pluginrun runs installed plugins' logic: before records are
// saved, when records change, and on schedules. Each run happens in the
// locked box of package jsvm, acting as the plugin's own user with only the
// access its approved permissions give.
package pluginrun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/clutchlabsapp/mission-flow/server/internal/filestore"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/clutchlabsapp/mission-flow/server/internal/actions"
	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/auth"
	"github.com/clutchlabsapp/mission-flow/server/internal/cipher"
	"github.com/clutchlabsapp/mission-flow/server/internal/connections"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/email"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins"
	"github.com/clutchlabsapp/mission-flow/server/internal/plugins/jsvm"
	"github.com/clutchlabsapp/mission-flow/server/internal/ratelimit"
	"github.com/clutchlabsapp/mission-flow/server/internal/records"
)

// Time limits for each kind of run.
const (
	BeforeSaveTime = 2 * time.Second
	EventTime      = 10 * time.Second
	ScheduleTime   = 30 * time.Second
	ActionTime     = 10 * time.Second
	// cacheFor is how long the list of active plugins is trusted. Installs
	// and removals here reset it at once; this covers other servers.
	cacheFor = 10 * time.Second
)

// Runner runs plugin logic.
type Runner struct {
	DB     *db.DB
	Cipher *cipher.Cipher
	Log    *slog.Logger
	// Lag is the event feed's read delay.
	Lag time.Duration
	// QueueEmail puts a message in the outbox.
	QueueEmail func(ctx context.Context, m *email.Message) error
	// HTTP makes plugins' web requests; nil uses one that reaches only
	// public addresses.
	HTTP *http.Client
	// OnAction hears of each action that changes status, such as a payment
	// completing.
	OnAction func(ctx context.Context, a actions.Action)
	// Files keeps records' files' bytes where an administrator chose.
	Files *filestore.Files
	// StorageTime is how long a storage call may run; 0 is StorageTime.
	StorageTime time.Duration

	mu       sync.Mutex
	active   []*plugins.Loaded
	loadedAt time.Time
	// key signs screen states.
	key []byte
	// fetchLimit counts screens' web requests.
	fetchLimit *ratelimit.Limiter
	// tokenCalls and publicCalls limit endpoint calls running at once.
	callsOnce               sync.Once
	tokenCalls, publicCalls chan struct{}
	// hookCalls limits webhook calls running at once.
	hooksOnce sync.Once
	hookCalls chan struct{}
	// tokens adds connections' keys to requests.
	tokens *connections.Tokens

	// Logs are written by one goroutine of their own: a plugin checking a
	// save runs while that save holds the database's write lock.
	logOnce  sync.Once
	logQueue chan logBatch
	pending  sync.WaitGroup
}

func (r *Runner) installer() plugins.Installer { return plugins.Installer{DB: r.DB} }

// Reset forgets the cached plugins, after one is installed or removed.
func (r *Runner) Reset() {
	r.mu.Lock()
	r.loadedAt = time.Time{}
	r.mu.Unlock()
}

// Installed is every installed plugin with logic, on or off.
func (r *Runner) Installed(ctx context.Context) ([]*plugins.Loaded, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if time.Since(r.loadedAt) < cacheFor {
		return r.active, nil
	}
	active, err := r.installer().ActiveCode(ctx)
	if err != nil {
		return nil, err
	}
	r.active, r.loadedAt = active, time.Now()
	return active, nil
}

// Active is every plugin with logic that is turned on: the ones whose
// hooks, screens and payments run.
func (r *Runner) Active(ctx context.Context) ([]*plugins.Loaded, error) {
	installed, err := r.Installed(ctx)
	if err != nil {
		return nil, err
	}
	var on []*plugins.Loaded
	for _, l := range installed {
		if l.Enabled {
			on = append(on, l)
		}
	}
	return on, nil
}

// Caller is the plugin acting as its own user: everything on its own
// objects; read, or read and write, on others its permissions name; and
// read, write or delete on the ones an administrator gave it, whatever its
// manifest asks for.
func Caller(l *plugins.Loaded) *auth.Context {
	perms := meta.PermissionSet{Objects: map[string]meta.ObjectPermission{}, Fields: map[string]meta.FieldAccess{}}
	for _, object := range l.Objects {
		perms.Objects[object] = meta.FullAccess
	}
	for _, p := range l.Manifest.Permissions {
		action, object, ok := strings.Cut(p, ":")
		if !ok || slices.Contains(l.Objects, object) {
			continue
		}
		current := perms.Objects[object]
		switch action {
		case "records.read":
			current.Read, current.ViewAll = true, true
		case "records.write":
			current = meta.ObjectPermission{Create: true, Read: true, Edit: true, ViewAll: true, ModifyAll: true}
		default:
			continue
		}
		perms.Objects[object] = current
	}
	for _, object := range l.Readable {
		current := perms.Objects[object]
		current.Read, current.ViewAll = true, true
		perms.Objects[object] = current
	}
	for _, object := range l.Writable {
		current := perms.Objects[object]
		current.Create, current.Read, current.Edit, current.ViewAll, current.ModifyAll = true, true, true, true, true
		perms.Objects[object] = current
	}
	for _, object := range l.Deletable {
		current := perms.Objects[object]
		current.Read, current.Edit, current.Delete, current.ViewAll, current.ModifyAll = true, true, true, true, true
		perms.Objects[object] = current
	}
	return &auth.Context{UserID: l.UserID, Name: l.Manifest.Name, Email: plugins.UserEmail(l.Manifest.ID), Permissions: perms}
}

// Service is the record service acting as someone, with plugins' checks
// before each save.
func (r *Runner) Service(caller *auth.Context) *records.Service {
	return &records.Service{DB: r.DB, Cipher: r.Cipher, Caller: caller, Log: r.Log, Lag: r.Lag, BeforeSave: r.BeforeSave,
		Files: r.Files}
}

// run makes one call into a plugin and keeps what it logged, and its
// failure if it failed.
func (r *Runner) run(ctx context.Context, l *plugins.Loaded, hook, function string, args []any, hosts map[string]jsvm.Host,
	limit time.Duration) (json.RawMessage, error) {
	result, err := jsvm.Run(ctx, jsvm.Call{Bundle: l.Logic, Function: function, Args: args, Hosts: hosts, Time: limit})
	logs := result.Logs
	if err != nil {
		logs = append(logs, jsvm.Log{Level: "error", Message: message(err)})
	}
	r.queueLogs(logBatch{pluginID: l.Manifest.ID, hook: hook, logs: logs})
	return result.Value, err
}

// message is an error as an administrator should read it.
func message(err error) string {
	var plugin *jsvm.Error
	if errors.As(err, &plugin) {
		return plugin.Message
	}
	var abort api.Abort
	if errors.As(err, &abort) {
		return abort.Reason
	}
	return err.Error()
}

// failed explains a plugin that could not finish, to whoever is saving.
func failed(l *plugins.Loaded, err error) error {
	return api.ValidationFailure{Errors: []api.FieldError{{
		Message: fmt.Sprintf("The %s plugin could not check this record: %s", l.Manifest.Name, message(err))}}}
}
