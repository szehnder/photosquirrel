import { writable } from 'svelte/store';
import type { PotentialMatch } from '../types';

export const comparisonModalOpen = writable(false);
export const currentMatch = writable<PotentialMatch | null>(null);

export function openMatchComparison(match: PotentialMatch) {
    currentMatch.set(match);
    comparisonModalOpen.set(true);
}

export function closeMatchComparison() {
    currentMatch.set(null);
    comparisonModalOpen.set(false);
} 