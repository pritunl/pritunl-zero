package endpoints

import (
	"time"

	"github.com/pritunl/pritunl-zero/telemetry"
)

const (
	StateType = "state"
)

type State struct {
	Timestamp  time.Time                `json:"timestamp"`
	Updates    []*telemetry.Update      `json:"updates"`
	Components *telemetry.ComponentData `json:"components"`
	Metrics    []*Sample                `json:"metrics,omitempty"`
	Kmsg       []*Kmsg                  `json:"kmsg,omitempty"`
}
