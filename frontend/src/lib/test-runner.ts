import { writable, derived } from 'svelte/store';

export interface TestState {
    isTestMode: boolean;
    currentTest: string;
    currentStep: string;
    results: TestResult[];
    isRunning: boolean;
    progress: number;
    total: number;
}

export interface TestResult {
    name: string;
    success: boolean;
    error?: string;
    duration: number;
    timestamp: string;
}

export interface TestStep {
    name: string;
    action: string;
    selector?: string;
    text?: string;
    timeout?: number;
    expected?: any;
    data?: Record<string, any>;
}

export const testState = writable<TestState>({
    isTestMode: false,
    currentTest: '',
    currentStep: '',
    results: [],
    isRunning: false,
    progress: 0,
    total: 0
});

export class UITestRunner {
    private highlightTimeout: NodeJS.Timeout | null = null;

    // DOM interaction methods
    async click(selector: string): Promise<void> {
        const element = document.querySelector(selector);
        if (!element) {
            throw new Error(`Element not found: ${selector}`);
        }

        // Highlight element during test
        this.highlightElement(element);

        // Create and dispatch click event
        const clickEvent = new MouseEvent('click', {
            bubbles: true,
            cancelable: true,
            view: window
        });

        element.dispatchEvent(clickEvent);

        // Wait for potential UI updates
        await this.wait(100);
    }

    async type(selector: string, text: string): Promise<void> {
        const element = document.querySelector(selector) as HTMLInputElement;
        if (!element) {
            throw new Error(`Input element not found: ${selector}`);
        }

        this.highlightElement(element);

        // Focus the element
        element.focus();

        // Clear existing value
        element.value = '';
        element.dispatchEvent(new Event('input', { bubbles: true }));

        // Type each character with realistic delay
        for (const char of text) {
            element.value += char;
            element.dispatchEvent(new Event('input', { bubbles: true }));
            await this.wait(50); // Realistic typing speed
        }

        // Dispatch change event
        element.dispatchEvent(new Event('change', { bubbles: true }));
    }

    async waitForElement(selector: string, timeout: number = 5000): Promise<Element> {
        const startTime = Date.now();

        while (Date.now() - startTime < timeout) {
            const element = document.querySelector(selector);
            if (element) {
                this.highlightElement(element);
                return element;
            }
            await this.wait(100);
        }

        throw new Error(`Element not found within ${timeout}ms: ${selector}`);
    }

    async waitForText(selector: string, expectedText: string, timeout: number = 5000): Promise<void> {
        const startTime = Date.now();

        while (Date.now() - startTime < timeout) {
            const element = document.querySelector(selector);
            if (element && element.textContent?.trim() === expectedText) {
                this.highlightElement(element);
                return;
            }
            await this.wait(100);
        }

        const element = document.querySelector(selector);
        const actualText = element?.textContent?.trim() || 'Element not found';
        throw new Error(`Text not found within ${timeout}ms. Expected: "${expectedText}", Got: "${actualText}"`);
    }

    async assertText(selector: string, expected: string): Promise<void> {
        const element = await this.waitForElement(selector);
        const actual = element.textContent?.trim();

        if (actual !== expected) {
            throw new Error(`Text assertion failed. Expected: "${expected}", Got: "${actual}"`);
        }
    }

    async assertElementCount(selector: string, expected: number): Promise<void> {
        const elements = document.querySelectorAll(selector);
        const actual = elements.length;

        if (actual !== expected) {
            throw new Error(`Element count assertion failed. Expected: ${expected}, Got: ${actual}`);
        }

        // Highlight all matching elements
        elements.forEach(el => this.highlightElement(el));
    }

    async assertElementExists(selector: string): Promise<void> {
        const element = document.querySelector(selector);
        if (!element) {
            throw new Error(`Element should exist but was not found: ${selector}`);
        }
        this.highlightElement(element);
    }

    async assertElementNotExists(selector: string): Promise<void> {
        const element = document.querySelector(selector);
        if (element) {
            this.highlightElement(element);
            throw new Error(`Element should not exist but was found: ${selector}`);
        }
    }

    async scrollToElement(selector: string): Promise<void> {
        const element = await this.waitForElement(selector);
        element.scrollIntoView({ behavior: 'smooth', block: 'center' });
        await this.wait(500); // Wait for scroll animation
    }

    async hover(selector: string): Promise<void> {
        const element = await this.waitForElement(selector);
        this.highlightElement(element);

        const hoverEvent = new MouseEvent('mouseenter', {
            bubbles: true,
            cancelable: true,
            view: window
        });

        element.dispatchEvent(hoverEvent);
        await this.wait(100);
    }

    async selectOption(selector: string, value: string): Promise<void> {
        const selectElement = document.querySelector(selector) as HTMLSelectElement;
        if (!selectElement) {
            throw new Error(`Select element not found: ${selector}`);
        }

        this.highlightElement(selectElement);

        selectElement.value = value;
        selectElement.dispatchEvent(new Event('change', { bubbles: true }));
        await this.wait(100);
    }

    async checkCheckbox(selector: string, checked: boolean = true): Promise<void> {
        const checkbox = document.querySelector(selector) as HTMLInputElement;
        if (!checkbox) {
            throw new Error(`Checkbox not found: ${selector}`);
        }

        this.highlightElement(checkbox);

        if (checkbox.checked !== checked) {
            checkbox.click();
        }
        await this.wait(100);
    }

    // Screenshot capture (would need backend integration)
    async takeScreenshot(name: string): Promise<string> {
        // This would call a backend method to capture screenshot
        // For now, return a placeholder
        return `screenshot_${name}_${Date.now()}.png`;
    }

    // Test execution helpers
    async executeStep(step: TestStep): Promise<TestResult> {
        const startTime = Date.now();
        let result: TestResult = {
            name: step.name,
            success: false,
            timestamp: new Date().toISOString(),
            duration: 0
        };

        try {
            // Update current step
            testState.update(state => ({ ...state, currentStep: step.name }));

            switch (step.action) {
                case 'click':
                    await this.click(step.selector!);
                    break;

                case 'type':
                    await this.type(step.selector!, step.text!);
                    break;

                case 'wait_for_element':
                    await this.waitForElement(step.selector!, step.timeout || 5000);
                    break;

                case 'wait_for_text':
                    await this.waitForText(step.selector!, step.text!, step.timeout || 5000);
                    break;

                case 'assert_text':
                    await this.assertText(step.selector!, step.text!);
                    break;

                case 'assert_element_count':
                    await this.assertElementCount(step.selector!, step.expected as number);
                    break;

                case 'assert_element_exists':
                    await this.assertElementExists(step.selector!);
                    break;

                case 'assert_element_not_exists':
                    await this.assertElementNotExists(step.selector!);
                    break;

                case 'scroll_to':
                    await this.scrollToElement(step.selector!);
                    break;

                case 'hover':
                    await this.hover(step.selector!);
                    break;

                case 'select_option':
                    await this.selectOption(step.selector!, step.text!);
                    break;

                case 'check':
                    await this.checkCheckbox(step.selector!, true);
                    break;

                case 'uncheck':
                    await this.checkCheckbox(step.selector!, false);
                    break;

                case 'wait':
                    const duration = (step.data?.duration as number) || 1000;
                    await this.wait(duration);
                    break;

                case 'screenshot':
                    const screenshotName = step.data?.name as string || step.name;
                    await this.takeScreenshot(screenshotName);
                    break;

                default:
                    throw new Error(`Unknown test action: ${step.action}`);
            }

            result.success = true;
        } catch (error) {
            result.error = error instanceof Error ? error.message : String(error);
        }

        result.duration = Date.now() - startTime;
        return result;
    }

    private highlightElement(element: Element): void {
        // Remove any existing highlights
        if (this.highlightTimeout) {
            clearTimeout(this.highlightTimeout);
        }

        // Add highlight class
        element.classList.add('test-highlight');

        // Remove highlight after delay
        this.highlightTimeout = setTimeout(() => {
            element.classList.remove('test-highlight');
        }, 1000);
    }

    private wait(ms: number): Promise<void> {
        return new Promise(resolve => setTimeout(resolve, ms));
    }

    // Utility methods for test development
    recordInteraction(event: Event): void {
        // This could record user interactions to help generate test specs
        const target = event.target as Element;
        const action = event.type;
        const selector = this.generateSelector(target);

        console.log('Test Recorder:', {
            action,
            selector,
            timestamp: new Date().toISOString()
        });
    }

    private generateSelector(element: Element): string {
        // Generate a reliable selector for the element
        if (element.id) {
            return `#${element.id}`;
        }

        const testId = element.getAttribute('data-testid');
        if (testId) {
            return `[data-testid="${testId}"]`;
        }

        // Fallback to class-based selector
        if (element.className) {
            const classes = element.className.split(' ').filter(c => c.trim());
            if (classes.length > 0) {
                return `.${classes[0]}`;
            }
        }

        // Ultimate fallback to tag name
        return element.tagName.toLowerCase();
    }
}

// Global instance for easy access
export const uiTestRunner = new UITestRunner();