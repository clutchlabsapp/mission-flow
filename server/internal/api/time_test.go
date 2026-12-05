package api

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTimeIsISO8601ToTheSecond(t *testing.T) {
	moment := time.Date(2026, 3, 4, 5, 6, 7, 890000000, time.FixedZone("x", 3600))
	out, _ := json.Marshal(struct {
		At    *Time `json:"at"`
		Never *Time `json:"never,omitempty"`
	}{At: TimeOf(&moment)})
	if string(out) != `{"at":"2026-03-04T04:06:07Z"}` {
		t.Errorf("json = %s", out)
	}
	var back Time
	if err := json.Unmarshal([]byte(`"2026-03-04T04:06:07.5Z"`), &back); err != nil || back.Second() != 7 {
		t.Errorf("read back = %v, %v", back, err)
	}
}
