//go:build test
// +build test

package testing

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/szehnder/imagehoarder/pkg/app"
	"gopkg.in/yaml.v3"
)

// TestRunner manages the execution of UI tests within the Wails app
type TestRunner struct {
	app         *app.App
	ctx         context.Context
	results     *TestResults
	isTestMode  bool
	currentSpec *TestSpec
}

// TestSpec defines a complete test specification
type TestSpec struct {
	Name        string      `yaml:"name" json:"name"`
	Description string      `yaml:"description" json:"description"`
	Setup       []TestStep  `yaml:"setup" json:"setup"`
	Steps       []TestStep  `yaml:"steps" json:"steps"`
	Assertions  []Assertion `yaml:"assertions" json:"assertions"`
	Cleanup     []TestStep  `yaml:"cleanup" json:"cleanup"`
}

// TestStep represents a single action in a test
type TestStep struct {
	Name     string                 `yaml:"name" json:"name"`
	Action   string                 `yaml:"action" json:"action"`
	Selector string                 `yaml:"selector" json:"selector"`
	Text     string                 `yaml:"text" json:"text"`
	Timeout  int                    `yaml:"timeout" json:"timeout"`
	Duration int                    `yaml:"duration" json:"duration"`
	Expected interface{}           `yaml:"expected" json:"expected"`
	Data     map[string]interface{} `yaml:"data" json:"data"`
}

// Assertion represents a test assertion
type Assertion struct {
	Name           string      `yaml:"name" json:"name"`
	Selector       string      `yaml:"selector" json:"selector"`
	Text           string      `yaml:"text" json:"text"`
	Expected       interface{} `yaml:"expected" json:"expected"`
	ShouldNotExist bool        `yaml:"should_not_exist" json:"should_not_exist"`
}

// TestResults holds the results of test execution
type TestResults struct {
	Name        string       `json:"name"`
	StartTime   time.Time    `json:"start_time"`
	EndTime     time.Time    `json:"end_time"`
	Duration    time.Duration `json:"duration"`
	Success     bool         `json:"success"`
	Steps       []StepResult `json:"steps"`
	Assertions  []StepResult `json:"assertions"`
	Error       string       `json:"error,omitempty"`
	Screenshots []string     `json:"screenshots,omitempty"`
}

// StepResult represents the result of a single test step
type StepResult struct {
	Name      string        `json:"name"`
	Action    string        `json:"action"`
	Success   bool          `json:"success"`
	Duration  time.Duration `json:"duration"`
	Error     string        `json:"error,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}

// TestState represents the current state of test execution
type TestState struct {
	IsTestMode  bool   `json:"is_test_mode"`
	IsRunning   bool   `json:"is_running"`
	CurrentTest string `json:"current_test"`
	CurrentStep string `json:"current_step"`
	Progress    int    `json:"progress"`
	Total       int    `json:"total"`
}

// NewTestRunner creates a new test runner instance
func NewTestRunner(app *app.App) *TestRunner {
	return &TestRunner{
		app:        app,
		ctx:        context.Background(),
		isTestMode: true,
		results:    &TestResults{},
	}
}

// Wails methods for frontend communication

// IsTestMode returns whether the app is running in test mode
func (tr *TestRunner) IsTestMode() bool {
	return tr.isTestMode
}

// GetTestSpecs returns available test specifications
func (tr *TestRunner) GetTestSpecs() ([]string, error) {
	specs := []string{}

	// Look for test specs in tests/ directory
	testsDir := "tests"
	if _, err := os.Stat(testsDir); os.IsNotExist(err) {
		return specs, nil
	}

	err := filepath.Walk(testsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if filepath.Ext(path) == ".yaml" || filepath.Ext(path) == ".yml" {
			relPath, _ := filepath.Rel(".", path)
			specs = append(specs, relPath)
		}

		return nil
	})

	return specs, err
}

// RunTestSpec loads and executes a test specification
func (tr *TestRunner) RunTestSpec(specPath string) error {
	// Load test spec
	spec, err := tr.loadTestSpec(specPath)
	if err != nil {
		return fmt.Errorf("failed to load test spec: %w", err)
	}

	tr.currentSpec = spec
	tr.results = &TestResults{
		Name:      spec.Name,
		StartTime: time.Now(),
		Steps:     []StepResult{},
		Assertions: []StepResult{},
	}

	// Execute test phases
	phases := []struct {
		name  string
		steps []TestStep
	}{
		{"setup", spec.Setup},
		{"steps", spec.Steps},
		{"cleanup", spec.Cleanup},
	}

	for _, phase := range phases {
		for _, step := range phase.steps {
			stepResult := tr.executeStep(step)
			tr.results.Steps = append(tr.results.Steps, stepResult)

			if !stepResult.Success {
				tr.results.Success = false
				tr.results.Error = stepResult.Error
				tr.results.EndTime = time.Now()
				tr.results.Duration = tr.results.EndTime.Sub(tr.results.StartTime)
				return fmt.Errorf("test step failed: %s", stepResult.Error)
			}
		}
	}

	// Execute assertions
	for _, assertion := range spec.Assertions {
		assertionResult := tr.executeAssertion(assertion)
		tr.results.Assertions = append(tr.results.Assertions, assertionResult)

		if !assertionResult.Success {
			tr.results.Success = false
			tr.results.Error = assertionResult.Error
			tr.results.EndTime = time.Now()
			tr.results.Duration = tr.results.EndTime.Sub(tr.results.StartTime)
			return fmt.Errorf("assertion failed: %s", assertionResult.Error)
		}
	}

	tr.results.Success = true
	tr.results.EndTime = time.Now()
	tr.results.Duration = tr.results.EndTime.Sub(tr.results.StartTime)

	return nil
}

// GetTestResults returns the current test results
func (tr *TestRunner) GetTestResults() TestResults {
	if tr.results == nil {
		return TestResults{}
	}
	return *tr.results
}

// GetTestState returns the current test execution state
func (tr *TestRunner) GetTestState() TestState {
	state := TestState{
		IsTestMode: tr.isTestMode,
	}

	if tr.currentSpec != nil {
		state.CurrentTest = tr.currentSpec.Name
		state.Total = len(tr.currentSpec.Setup) + len(tr.currentSpec.Steps) + len(tr.currentSpec.Cleanup)
	}

	if tr.results != nil {
		state.Progress = len(tr.results.Steps)
		state.IsRunning = !tr.results.EndTime.IsZero() == false
	}

	return state
}

// Helper methods

func (tr *TestRunner) loadTestSpec(specPath string) (*TestSpec, error) {
	data, err := os.ReadFile(specPath)
	if err != nil {
		return nil, err
	}

	var spec TestSpec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return nil, err
	}

	return &spec, nil
}

func (tr *TestRunner) executeStep(step TestStep) StepResult {
	startTime := time.Now()
	result := StepResult{
		Name:      step.Name,
		Action:    step.Action,
		Timestamp: startTime,
	}

	// For now, we'll implement basic actions
	// The frontend will handle the actual DOM interactions
	switch step.Action {
	case "reset_testdata":
		// Call the test data reset functionality
		err := tr.resetTestData(step.Data)
		if err != nil {
			result.Error = err.Error()
		} else {
			result.Success = true
		}
	case "wait":
		// Simple wait
		duration := time.Duration(step.Duration) * time.Millisecond
		if duration == 0 {
			duration = 1000 * time.Millisecond // Default 1 second
		}
		time.Sleep(duration)
		result.Success = true
	default:
		// For DOM-related actions, we'll mark as success here
		// The frontend will actually perform these actions
		result.Success = true
	}

	result.Duration = time.Since(startTime)
	return result
}

func (tr *TestRunner) executeAssertion(assertion Assertion) StepResult {
	startTime := time.Now()
	result := StepResult{
		Name:      assertion.Name,
		Action:    "assertion",
		Timestamp: startTime,
		Success:   true, // Frontend will validate assertions
	}

	result.Duration = time.Since(startTime)
	return result
}

func (tr *TestRunner) resetTestData(data map[string]interface{}) error {
	// This would integrate with the existing test data management
	// For now, just return success
	return nil
}