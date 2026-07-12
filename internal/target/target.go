package target

import "fmt"

// Target represents which Bootstrap version to emit.
type Target int

const (
	TargetBS5 Target = iota
	TargetBS6
)

func (t Target) String() string {
	switch t {
	case TargetBS5:
		return "bootstrap5"
	default:
		return "bootstrap5"
	}
}

// ParseTarget converts a CLI string argument into a Target.
func ParseTarget(s string) (Target, error) {
	switch s {
	case "bootstrap5", "bs5", "5":
		return TargetBS5, nil
	default:
		return TargetBS5, fmt.Errorf("unknown target %q — use bootstrap5", s)
	}
}
