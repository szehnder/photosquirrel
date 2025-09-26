# Embedded UI Testing System for Photo Squirrel

## Problem: Wails Testing Gap

Traditional E2E tools (Cypress, Playwright) **don't work** with Wails because:
- Wails uses **native webviews** (WebView2, WebKit) not Chromium
- E2E tools expect standard browser engines
- Wails testing ecosystem is immature compared to Electron

## Solution: Self-Testing Application

Build the test runner **into the app itself** - a clever approach that works with any framework!

## Architecture Overview

### Test Mode Activation
```bash
# Build with test mode enabled
wails build -tags test

# Run app in test mode
./build/bin/photosquirrel --test-mode --test-spec=./tests/duplicate-detection.yaml

# Development test mode
wails dev -tags test
```

### Components

```
┌───────────────────────────────────────────────────────────────┐
│                    Wails App + Test Runner                   │
│                                                               │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────── │
│  │    Go       │  │   Svelte    │  │    Test     │  │  Result   │ │
│  │  Backend    │  │  Frontend   │  │   Runner    │  │  Logger   │ │
│  │             │  │             │  │             │  │           │ │
│  │ • Test data │  │ • Test UI   │  │ • DOM query │  │ • Reports │ │
│  │ • Test APIs │  │ • Test mode │  │ • Events    │  │ • Screenshots│ │
│  │ • Cleanup   │  │ • Overlays  │  │ • Assert    │  │ • Videos  │ │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────── │
└───────────────────────────────────────────────────────────────┘
```

## Test Specification Format

### YAML-based Test Specs (Cypress-like syntax)

```yaml
# tests/duplicate-detection.yaml
name: "Basic Duplicate Detection"
description: "Test scanning and finding duplicates in reset testdata"

setup:
  - action: "reset_testdata"
    scenario: "basic"
  - action: "wait"
    duration: 1000

steps:
  - name: "Open scan modal"
    action: "click"
    selector: "[data-testid='scan-button']"

  - name: "Enter folder path"
    action: "type"
    selector: "[data-testid='folder-input']"
    text: "testdata/simple-test"

  - name: "Start scan"
    action: "click"
    selector: "[data-testid='start-scan-button']"

  - name: "Wait for scan completion"
    action: "wait_for_element"
    selector: "[data-testid='scan-complete']"
    timeout: 30000

  - name: "Check images found"
    action: "assert_text"
    selector: "[data-testid='images-found-count']"
    expected: "2"

  - name: "Navigate to duplicates"
    action: "click"
    selector: "[data-testid='duplicates-tab']"

  - name: "Verify duplicate found"
    action: "assert_element_count"
    selector: "[data-testid='duplicate-match']"
    expected: 1

assertions:
  - name: "No error messages"
    selector: "[data-testid='error-message']"
    should_not_exist: true

  - name: "Processing completed"
    selector: "[data-testid='processing-status']"
    text: "Complete"

cleanup:
  - action: "cleanup_scan_data"
  - action: "close_modals"


## Implementation Details

### 1. Go Backend Extensions

```go
// pkg/testing/test-runner.go
package testing

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    "github.com/szehnder/imagehoarder/pkg/app"
)

type TestRunner struct {
    app         *app.App
    ctx         context.Context
    results     *TestResults
    isTestMode  bool
}

type TestSpec struct {
    Name        string      `yaml:"name" json:"name"`
    Description string      `yaml:"description" json:"description"`
    Setup       []TestStep  `yaml:"setup" json:"setup"`
    Steps       []TestStep  `yaml:"steps" json:"steps"`
    Assertions  []Assertion `yaml:"assertions" json:"assertions"`
    Cleanup     []TestStep  `yaml:"cleanup" json:"cleanup"`
}

type TestStep struct {
    Name     string            `yaml:"name" json:"name"`
    Action   string            `yaml:"action" json:"action"`
    Selector string            `yaml:"selector" json:"selector"`
    Text     string            `yaml:"text" json:"text"`
    Timeout  int               `yaml:"timeout" json:"timeout"`
    Data     map[string]interface{} `yaml:"data" json:"data"`
}

// Wails methods for frontend
func (tr *TestRunner) RunTestSpec(specPath string) error {
    // Load and execute test specification
}

func (tr *TestRunner) GetTestResults() TestResults {
    // Return current test execution results
}

func (tr *TestRunner) IsTestMode() bool {
    return tr.isTestMode
}
```

### 2. Svelte Frontend Extensions

```typescript
// frontend/src/lib/test-runner.ts
import { writable, derived } from 'svelte/store';

export interface TestState {
    isTestMode: boolean;
    currentTest: string;
    currentStep: string;
    results: TestResult[];
    isRunning: boolean;
}

export const testState = writable<TestState>({
    isTestMode: false,
    currentTest: '',
    currentStep: '',
    results: [],
    isRunning: false
});

export class UITestRunner {

    // DOM interaction methods
    async click(selector: string): Promise<void> {
        const element = document.querySelector(selector);
        if (!element) throw new Error(`Element not found: ${selector}`);

        // Highlight element during test
        this.highlightElement(element);

        // Simulate click
        element.dispatchEvent(new MouseEvent('click', { bubbles: true }));
        await this.wait(100); // Small delay for UI updates
    }

    async type(selector: string, text: string): Promise<void> {
        const element = document.querySelector(selector) as HTMLInputElement;
        if (!element) throw new Error(`Input not found: ${selector}`);

        this.highlightElement(element);

        // Clear and type
        element.value = '';
        element.focus();

        for (const char of text) {
            element.value += char;
            element.dispatchEvent(new Event('input', { bubbles: true }));
            await this.wait(50); // Realistic typing speed
        }
    }

    async waitForElement(selector: string, timeout: number = 5000): Promise<Element> {
        const startTime = Date.now();

        while (Date.now() - startTime < timeout) {
            const element = document.querySelector(selector);
            if (element) return element;
            await this.wait(100);
        }

        throw new Error(`Element not found within ${timeout}ms: ${selector}`);
    }

    async assertText(selector: string, expected: string): Promise<void> {
        const element = await this.waitForElement(selector);
        const actual = element.textContent?.trim();

        if (actual !== expected) {
            throw new Error(`Text assertion failed. Expected: "${expected}", Got: "${actual}"`);
        }
    }

    private highlightElement(element: Element): void {
        element.classList.add('test-highlight');
        setTimeout(() => element.classList.remove('test-highlight'), 1000);
    }

    private wait(ms: number): Promise<void> {
        return new Promise(resolve => setTimeout(resolve, ms));
    }
}
```

### 3. Test UI Overlay

```svelte
<!-- frontend/src/components/TestRunner.svelte -->
<script lang="ts">
    import { testState } from '$lib/test-runner';
    import { IsTestMode, RunTestSpec } from '$lib/wailsjs/go/testing/TestRunner';

    let isVisible = false;
    let testSpecs: string[] = [];
    let selectedSpec = '';
    let results: TestResult[] = [];

    onMount(async () => {
        const testMode = await IsTestMode();
        if (testMode) {
            isVisible = true;
            // Load available test specs
        }
    });

    async function runTest() {
        try {
            testState.update(state => ({ ...state, isRunning: true }));
            await RunTestSpec(selectedSpec);
            // Update results
        } catch (error) {
            console.error('Test failed:', error);
        } finally {
            testState.update(state => ({ ...state, isRunning: false }));
        }
    }
</script>

{#if isVisible}
<div class="test-overlay" class:running={$testState.isRunning}>
    <div class="test-panel">
        <h3>🧪 Test Runner</h3>

        <div class="test-controls">
            <select bind:value={selectedSpec}>
                <option value="">Select test spec...</option>
                {#each testSpecs as spec}
                    <option value={spec}>{spec}</option>
                {/each}
            </select>

            <button on:click={runTest} disabled={!selectedSpec || $testState.isRunning}>
                {$testState.isRunning ? 'Running...' : 'Run Test'}
            </button>
        </div>

        {#if $testState.currentTest}
        <div class="current-test">
            <strong>Running:</strong> {$testState.currentTest}
            <br>
            <strong>Step:</strong> {$testState.currentStep}
        </div>
        {/if}

        <div class="test-results">
            {#each results as result}
                <div class="result-item" class:success={result.success} class:failed={!result.success}>
                    {result.name}: {result.success ? '✅' : '❌'}
                    {#if result.error}
                        <details>
                            <summary>Error Details</summary>
                            <pre>{result.error}</pre>
                        </details>
                    {/if}
                </div>
            {/each}
        </div>
    </div>
</div>
{/if}

<style>
    .test-overlay {
        position: fixed;
        top: 10px;
        right: 10px;
        width: 300px;
        background: rgba(0, 0, 0, 0.9);
        color: white;
        border-radius: 8px;
        padding: 16px;
        z-index: 10000;
        font-size: 12px;
    }

    .test-overlay.running {
        border: 2px solid #00ff00;
        box-shadow: 0 0 10px rgba(0, 255, 0, 0.5);
    }

    :global(.test-highlight) {
        outline: 3px solid #00ff00 !important;
        background: rgba(0, 255, 0, 0.1) !important;
        transition: all 0.3s ease;
    }

    .result-item.success { color: #00ff00; }
    .result-item.failed { color: #ff4444; }
</style>
```

### 4. Build Integration

```go
// main.go - Test mode integration
//go:build test
// +build test

package main

import (
    "flag"
    "log"
    "github.com/szehnder/imagehoarder/pkg/testing"
)

var (
    testMode = flag.Bool("test-mode", false, "Enable test mode")
    testSpec = flag.String("test-spec", "", "Test specification file to run")
)

func main() {
    flag.Parse()

    // Normal app setup...
    app := app.NewApp(injector)

    // Add test runner if in test mode
    var testRunner *testing.TestRunner
    if *testMode {
        testRunner = testing.NewTestRunner(app)
        log.Println("🧪 Test mode enabled")

        if *testSpec != "" {
            // Auto-run test spec on startup
            go func() {
                time.Sleep(2 * time.Second) // Wait for UI to load
                if err := testRunner.RunTestSpec(*testSpec); err != nil {
                    log.Printf("Test failed: %v", err)
                }
            }()
        }
    }

    // Wails options with test bindings
    options := &options.App{
        // ... normal options
        Bind: []interface{}{
            app,
            testRunner, // Add test runner bindings
        },
    }

    wails.Run(options)
}
```

## Usage Examples

### 1. Development Testing
```bash
# Start in test mode for manual test creation
wails dev -tags test

# UI shows test overlay, you can:
# - Record interactions
# - Run existing tests
# - Debug test failures
```

### 2. CI/CD Integration
```bash
#!/bin/bash
# ci/run-ui-tests.sh

# Build test version
wails build -tags test

# Run each test spec
for spec in tests/*.yaml; do
    echo "Running test: $spec"
    timeout 60s ./build/bin/photosquirrel --test-mode --test-spec="$spec"

    if [ $? -ne 0 ]; then
        echo "❌ Test failed: $spec"
        exit 1
    fi
done

echo "✅ All UI tests passed!"
```

### 3. Automated Regression Testing
```bash
# Run nightly regression tests
./scripts/run-regression-tests.sh

# Tests include:
# - Basic duplicate detection
# - Large dataset performance
# - Configuration edge cases
# - Error handling scenarios
```

## Benefits of This Approach

### ✅ **Advantages**
1. **Works with Wails**: No external tool compatibility issues
2. **Real Environment**: Tests run in actual webview, not simulated browser
3. **Full Integration**: Tests entire stack including Go ↔ Svelte communication
4. **Visual Feedback**: See tests running with highlights and overlays
5. **Self-Contained**: No external dependencies or setup complexity
6. **Flexible**: Easy to add new test actions and assertions
7. **CI/CD Ready**: Headless execution for automated testing

### ⚠️ **Limitations**
1. **Custom Implementation**: More work than using existing tools
2. **Platform Specific**: Webview behavior might vary across OS
3. **Limited Ecosystem**: Can't leverage Cypress/Playwright plugins
4. **Maintenance**: Need to maintain our own test framework

## Implementation Roadmap

### Phase 1: Foundation (1 week)
- [ ] Add test mode build tags
- [ ] Create basic test runner infrastructure
- [ ] Implement core DOM interaction methods
- [ ] Add test overlay UI component

### Phase 2: Test Specs (1 week)
- [ ] Design YAML test specification format
- [ ] Implement test spec parser and executor
- [ ] Add screenshot and video capture
- [ ] Create first basic duplicate detection test

### Phase 3: Advanced Features (1 week)
- [ ] Add performance monitoring
- [ ] Implement test recording mode
- [ ] Add assertion library
- [ ] Create CI/CD integration scripts

### Phase 4: Production Ready (1 week)
- [ ] Error handling and recovery
- [ ] Test result reporting
- [ ] Documentation and examples
- [ ] Performance optimization

This embedded approach gives you **Cypress-like functionality** specifically designed for Wails, with the bonus of testing your actual production code path rather than a simulated environment!