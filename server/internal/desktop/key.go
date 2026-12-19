package desktop

import (
	"fmt"
	"os"
	"strings"

	"github.com/clutchlabsapp/mission-flow/server/internal/keys"
	"github.com/clutchlabsapp/mission-flow/server/internal/startup"
)

// LoadKey reads the encryption key from its hidden file, making one when the
// app is new on this computer: no key file and no database yet. A database
// without its key is never given a new one, which would leave its encrypted
// values unreadable; the app stops and says where the key belongs instead.
func LoadKey(p Paths) (key string, created bool, err error) {
	saved, err := os.ReadFile(p.Key)
	if err == nil {
		return strings.TrimSpace(string(saved)), false, nil
	}
	if !os.IsNotExist(err) {
		return "", false, err
	}
	if exists(p.Database) {
		return "", false, startup.Error(fmt.Sprintf("The encryption key is missing. MissionFlow keeps it in %s; "+
			"put the key file you saved back there, then open MissionFlow again.", p.Key))
	}
	key = keys.Generate()
	if err := os.WriteFile(p.Key, []byte(key+"\n"), 0o600); err != nil {
		return "", false, err
	}
	if err := hide(p.Key); err != nil {
		return "", false, err
	}
	return key, true, nil
}
