// Package arcagent provides the public artifact, validation, and rendering
// library for arc-agent.
//
// The package owns the deterministic side of the system design workflow:
// canonical workspace filenames, typed YAML artifact contracts, source and
// workspace validation, and rendering of DESIGN.md and diagram.mmd. It does not
// invoke agents or mutate workflow state; orchestration lives under
// internal/workflow.
package arcagent
