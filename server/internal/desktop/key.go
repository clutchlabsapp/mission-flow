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
	if err != nil && !os.IsNotExist(err) {
		return "", false, err
	}
	// An empty file, left by a disk that filled up, is no key.
	if key := strings.TrimSpace(string(saved)); key != "" {
		return key, false, nil
	}
	if exists(p.Database) {
		return "", false, startup.Error(fmt.Sprintf("The encryption key is missing. MissionFlow keeps it in %s; "+
			"put the key file you saved back there, then open MissionFlow again.", p.Key))
	}
	key = keys.Generate()
	if err = writeAtomically(p.Key, []byte(key+"\n")); err == nil {
		err = hide(p.Key)
	}
	if err != nil {
		return "", false, err
	}
	return key, true, nil
}
