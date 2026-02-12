package compliance

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDatabase(t *testing.T) {
	// Act
	db, err := LoadDatabase()

	// Assert
	require.NoError(t, err, "LoadDatabase should not return an error")
	assert.NotNil(t, db, "Database should not be nil")
	assert.NotEmpty(t, db.mappings, "Database should have loaded mappings")
}

func TestGetFramework_CIS_AWS(t *testing.T) {
	// Arrange
	db, err := LoadDatabase()
	require.NoError(t, err)

	// Act
	mapping, err := db.GetFramework("cis-aws")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, mapping)
	assert.Equal(t, "cis-aws", mapping.Framework)
	assert.Equal(t, "3.0.0", mapping.Version)
	assert.Equal(t, "free", mapping.Tier)
	assert.NotEmpty(t, mapping.Controls)
	assert.Equal(t, 20, len(mapping.Controls), "Should have 20 controls")
}

func TestGetFramework_NotFound(t *testing.T) {
	// Arrange
	db, err := LoadDatabase()
	require.NoError(t, err)

	// Act
	mapping, err := db.GetFramework("non-existent-framework")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, mapping)
	assert.Contains(t, err.Error(), "framework non-existent-framework not found")
}

func TestGetAllFrameworks(t *testing.T) {
	// Arrange
	db, err := LoadDatabase()
	require.NoError(t, err)

	// Act
	frameworks := db.GetAllFrameworks()

	// Assert
	assert.NotEmpty(t, frameworks)
	assert.Contains(t, frameworks, "cis-aws")
}

func TestFindControlByCheckID_Found(t *testing.T) {
	// Arrange
	db, err := LoadDatabase()
	require.NoError(t, err)

	// Act - CKV_AWS_19 maps to CIS-2.1.1 (S3 encryption)
	control, err := db.FindControlByCheckID("cis-aws", "aws", "CKV_AWS_19")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, control)
	assert.Equal(t, "CIS-2.1.1", control.ID)
	assert.Equal(t, "Ensure S3 Bucket encryption is enabled", control.Name)
	assert.Equal(t, "high", control.Severity)
}

func TestFindControlByCheckID_NotFound(t *testing.T) {
	// Arrange
	db, err := LoadDatabase()
	require.NoError(t, err)

	// Act
	control, err := db.FindControlByCheckID("cis-aws", "aws", "INVALID_CHECK_ID")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, control)
	assert.Contains(t, err.Error(), "control not found")
}

func TestControlMapping_Structure(t *testing.T) {
	// Arrange
	db, err := LoadDatabase()
	require.NoError(t, err)

	mapping, err := db.GetFramework("cis-aws")
	require.NoError(t, err)

	// Act & Assert - Verify structure of first control
	assert.NotEmpty(t, mapping.Controls)

	firstControl := mapping.Controls[0]
	assert.NotEmpty(t, firstControl.ID)
	assert.NotEmpty(t, firstControl.Name)
	assert.NotEmpty(t, firstControl.Category)
	assert.NotEmpty(t, firstControl.Description)
	assert.NotEmpty(t, firstControl.Severity)
	assert.Contains(t, []string{"critical", "high", "medium", "low"}, firstControl.Severity)

	// Check AWS implementation exists
	assert.Contains(t, firstControl.Implementations, "aws")
	awsImpl := firstControl.Implementations["aws"]

	// Should have either IaC or runtime checks (or both)
	hasChecks := len(awsImpl.Checks.IaC) > 0 || len(awsImpl.Checks.Runtime) > 0
	assert.True(t, hasChecks, "Control should have at least one check defined")
}

func TestControlMapping_AllControlsHaveRequiredFields(t *testing.T) {
	// Arrange
	db, err := LoadDatabase()
	require.NoError(t, err)

	mapping, err := db.GetFramework("cis-aws")
	require.NoError(t, err)

	// Act & Assert - Check all controls have required fields
	for _, control := range mapping.Controls {
		assert.NotEmpty(t, control.ID, "Control ID should not be empty")
		assert.NotEmpty(t, control.Name, "Control name should not be empty")
		assert.NotEmpty(t, control.Severity, "Control severity should not be empty")
		assert.NotEmpty(t, control.Implementations, "Control should have implementations")

		// Verify AWS implementation
		awsImpl, exists := control.Implementations["aws"]
		assert.True(t, exists, "Control %s should have AWS implementation", control.ID)

		// Each check should have required fields
		for _, check := range awsImpl.Checks.IaC {
			assert.NotEmpty(t, check.Tool, "IaC check should have tool specified")
			assert.NotEmpty(t, check.CheckID, "IaC check should have check_id")
			assert.NotEmpty(t, check.Description, "IaC check should have description")
		}

		for _, check := range awsImpl.Checks.Runtime {
			assert.NotEmpty(t, check.Tool, "Runtime check should have tool specified")
			assert.NotEmpty(t, check.CheckID, "Runtime check should have check_id")
			assert.NotEmpty(t, check.Description, "Runtime check should have description")
		}
	}
}
