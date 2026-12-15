package telemetry

import (
	"strconv"
	"strings"

	"github.com/pritunl/pritunl-zero/utils"
)

const (
	Process = "process"
	Module  = "module"
	Port    = "port"

	ComponentsLimit = 2048
	componentsName  = 128
)

type ComponentData struct {
	Processes []string `bson:"processes" json:"processes"`
	Modules   []string `bson:"modules" json:"modules"`
	Ports     []string `bson:"ports" json:"ports"`
}

func NewComponentData() *ComponentData {
	return &ComponentData{
		Processes: []string{},
		Modules:   []string{},
		Ports:     []string{},
	}
}

func (c *ComponentData) Len() int {
	if c == nil {
		return 0
	}
	return len(c.Processes) + len(c.Modules) + len(c.Ports)
}

func (c *ComponentData) Normalize() {
	if c.Processes == nil {
		c.Processes = []string{}
	}
	if c.Modules == nil {
		c.Modules = []string{}
	}
	if c.Ports == nil {
		c.Ports = []string{}
	}
}

func validPort(name string) bool {
	proto, portStr, ok := strings.Cut(name, "/")
	if !ok || (proto != "tcp" && proto != "udp") {
		return false
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 ||
		strconv.Itoa(port) != portStr {

		return false
	}

	return true
}

func validateNames(names []string, isPort bool) (
	valid []string, invalid int) {

	valid = []string{}
	seen := map[string]bool{}

	for _, name := range names {
		name = utils.FilterStr(name, componentsName)
		if name == "" || (isPort && !validPort(name)) {
			invalid += 1
			continue
		}

		if seen[name] {
			continue
		}
		seen[name] = true

		valid = append(valid, name)
		if len(valid) >= ComponentsLimit {
			break
		}
	}

	return
}

func (c *ComponentData) Validate() (clean *ComponentData, invalid int) {
	clean = NewComponentData()
	if c == nil {
		return
	}

	var n int
	clean.Processes, n = validateNames(c.Processes, false)
	invalid += n
	clean.Modules, n = validateNames(c.Modules, false)
	invalid += n
	clean.Ports, n = validateNames(c.Ports, true)
	invalid += n

	return
}
