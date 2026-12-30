package ecosystem

const (
	DebugModeStatusComplete string = "Completed"
	DebugModeStatusFailed   string = "Failed"
)

// DebugMode represents an object holding information about the debug mode in the ecosystem.
type DebugMode struct {
	// Phase defines the current general state the resource is in.
	Phase string
}

// IsActive returns true as long as the debug mode is not completed.
// A failed debug mode is still active because the debug mode operator keeps retrying.
func (d *DebugMode) IsActive() bool {
	return d.Phase != DebugModeStatusComplete
}
