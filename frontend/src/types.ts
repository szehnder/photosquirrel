import type { models } from '../wailsjs/go/models';

export interface PotentialMatch {
    sourceImage: string;
    targetImage: string;
    similarity: number;
    originalMatch: models.PotentialMatchDetails;
} 