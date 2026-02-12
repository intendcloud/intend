package compliance

// ControlMapping represents a compliance framework mapping file
type ControlMapping struct {
	Framework   string    `json:"framework"`
	Version     string    `json:"version"`
	Tier        string    `json:"tier"`
	LastUpdated string    `json:"last_updated"`
	Description string    `json:"description"`
	Controls    []Control `json:"controls"`
}

// Control represents a single compliance control
type Control struct {
	ID              string                    `json:"id"`
	Name            string                    `json:"name"`
	Category        string                    `json:"category"`
	Description     string                    `json:"description"`
	Severity        string                    `json:"severity"`
	Implementations map[string]Implementation `json:"implementations"`
}

// Implementation defines how a control is implemented for a specific provider
type Implementation struct {
	Checks CheckDefinitions `json:"checks"`
}

// CheckDefinitions contains IaC and runtime checks
type CheckDefinitions struct {
	IaC     []Check `json:"iac"`
	Runtime []Check `json:"runtime"`
}

// Check represents a single scanner check
type Check struct {
	Tool          string   `json:"tool"`
	CheckID       string   `json:"check_id"`
	Description   string   `json:"description"`
	ResourceTypes []string `json:"resource_types,omitempty"`
}
