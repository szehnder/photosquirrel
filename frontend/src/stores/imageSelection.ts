import { writable, derived, type Readable } from 'svelte/store';

/**
 * Custom store for managing image selection state with proper Svelte reactivity
 * Solves the issue where JavaScript Sets don't trigger reactivity when mutated
 */
class ImageSelectionStore {
    private _selections = writable<Set<number>>(new Set());

    /**
     * Subscribe to selection changes
     */
    subscribe(callback: (selections: Set<number>) => void): () => void {
        return this._selections.subscribe(callback);
    }

    /**
     * Select an image by ID
     */
    select(imageId: number): void {
        this._selections.update(selections => {
            const newSelections = new Set(selections);
            newSelections.add(imageId);
            return newSelections;
        });
    }

    /**
     * Deselect an image by ID
     */
    deselect(imageId: number): void {
        this._selections.update(selections => {
            const newSelections = new Set(selections);
            newSelections.delete(imageId);
            return newSelections;
        });
    }

    /**
     * Toggle selection state of an image
     */
    toggle(imageId: number): void {
        this._selections.update(selections => {
            const newSelections = new Set(selections);
            if (newSelections.has(imageId)) {
                newSelections.delete(imageId);
            } else {
                newSelections.add(imageId);
            }
            return newSelections;
        });
    }

    /**
     * Select all images from the provided list
     */
    selectAll(imageIds: number[]): void {
        this._selections.update(() => new Set(imageIds));
    }

    /**
     * Deselect all images
     */
    deselectAll(): void {
        this._selections.set(new Set());
    }

    /**
     * Check if an image is selected
     */
    isSelected(imageId: number): boolean {
        let isSelected = false;
        this._selections.subscribe(selections => {
            isSelected = selections.has(imageId);
        })();
        return isSelected;
    }

    /**
     * Get array of selected image IDs
     */
    getSelectedIds(): number[] {
        let selectedIds: number[] = [];
        this._selections.subscribe(selections => {
            selectedIds = Array.from(selections);
        })();
        return selectedIds;
    }

    /**
     * Get count of selected images
     */
    getCount(): number {
        let count = 0;
        this._selections.subscribe(selections => {
            count = selections.size;
        })();
        return count;
    }

    /**
     * Clear all selections
     */
    clear(): void {
        this._selections.set(new Set());
    }

    /**
     * Keep only selections that exist in the provided image IDs
     * Useful when filtering or changing the visible dataset
     */
    retainOnly(validImageIds: number[]): void {
        const validSet = new Set(validImageIds);
        this._selections.update(selections => {
            const filteredSelections = new Set<number>();
            for (const id of selections) {
                if (validSet.has(id)) {
                    filteredSelections.add(id);
                }
            }
            return filteredSelections;
        });
    }

    /**
     * Get a derived store for the selected IDs array
     * Useful for reactive statements that need the array form
     */
    get selectedIds(): Readable<number[]> {
        return derived(this._selections, selections => Array.from(selections));
    }

    /**
     * Get a derived store for the selection count
     * Useful for displaying selection counts reactively
     */
    get count(): Readable<number> {
        return derived(this._selections, selections => selections.size);
    }

    /**
     * Create a derived store that checks if a specific image is selected
     */
    createIsSelectedStore(imageId: number): Readable<boolean> {
        return derived(this._selections, selections => selections.has(imageId));
    }
}

// Export singleton instance
export const imageSelectionStore = new ImageSelectionStore();

// Export the class type for potential future use
export type { ImageSelectionStore };