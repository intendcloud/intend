package compliance

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed mappings/*.json
var mappingsFS embed.FS

// Database holds all compliance framework mappings
type Database struct {
	mappings map[string]*ControlMapping
}

// LoadDatabase loads all compliance framework mappings from embedded files
func LoadDatabase() (*Database, error) {
	db := &Database{
		mappings: make(map[string]*ControlMapping),
	}

	// Load CIS AWS (free tier)
	if err := db.loadFramework("cis-aws", "mappings/cis-aws-v3.0.0.json"); err != nil {
		return nil, err
	}

	// TODO: Load other frameworks (SOC2, ISO 27001, etc.) in future iterations

	return db, nil
}

// loadFramework loads a single framework mapping file
func (db *Database) loadFramework(key, path string) error {
	data, err := mappingsFS.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read framework file %s: %w", path, err)
	}

	var mapping ControlMapping
	if err := json.Unmarshal(data, &mapping); err != nil {
		return fmt.Errorf("failed to parse framework file %s: %w", path, err)
	}

	db.mappings[key] = &mapping
	return nil
}

// GetFramework retrieves a framework mapping by name
func (db *Database) GetFramework(name string) (*ControlMapping, error) {
	mapping, ok := db.mappings[name]
	if !ok {
		return nil, fmt.Errorf("framework %s not found (available: cis-aws)", name)
	}
	return mapping, nil
}

// GetAllFrameworks returns all loaded framework names
func (db *Database) GetAllFrameworks() []string {
	frameworks := make([]string, 0, len(db.mappings))
	for key := range db.mappings {
		frameworks = append(frameworks, key)
	}
	return frameworks
}

// FindControlByCheckID finds a control that contains a specific check ID
func (db *Database) FindControlByCheckID(framework, provider, checkID string) (*Control, error) {
	mapping, err := db.GetFramework(framework)
	if err != nil {
		return nil, err
	}

	for i := range mapping.Controls {
		control := &mapping.Controls[i]
		impl, ok := control.Implementations[provider]
		if !ok {
			continue
		}

		// Check IaC checks
		for _, check := range impl.Checks.IaC {
			if check.CheckID == checkID {
				return control, nil
			}
		}

		// Check runtime checks
		for _, check := range impl.Checks.Runtime {
			if check.CheckID == checkID {
				return control, nil
			}
		}
	}

	return nil, fmt.Errorf("control not found for check ID %s in framework %s", checkID, framework)
}
