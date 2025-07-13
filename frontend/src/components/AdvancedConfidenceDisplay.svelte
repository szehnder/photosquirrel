<script lang="ts">
    import { models } from '../../wailsjs/go/models';

    export let match: models.PotentialMatchDetails;

    interface ConfidenceBreakdown {
        hash_distance: number;
        hash_score: number;
        size_ratio: number;
        size_score: number;
        dimension_ratio: number;
        dimension_score: number;
        pixel_ratio: number;
        pixel_score: number;
        name_similarity: number;
        name_score: number;
    }

    interface MatchDetails {
        confidence: number;
        recommendation: string;
        breakdown: ConfidenceBreakdown;
    }

    let matchDetails: MatchDetails | null = null;

    $: {
        if (match.match_details && Array.isArray(match.match_details)) {
            try {
                const detailsStr = new TextDecoder().decode(new Uint8Array(match.match_details));
                matchDetails = JSON.parse(detailsStr);
            } catch (e) {
                console.error('Error parsing match details:', e);
            }
        }
    }

    function getRecommendationText(recommendation: string): string {
        switch (recommendation) {
            case 'identical':
                return 'Images are identical';
            case 'keep_target':
                return 'Keep target image (likely original)';
            case 'keep_match':
                return 'Keep match image (likely original)';
            case 'manual_review':
                return 'Manual review required';
            default:
                return 'Unknown recommendation';
        }
    }

    function getRecommendationColor(recommendation: string): string {
        switch (recommendation) {
            case 'identical':
                return 'text-green-600 bg-green-100';
            case 'keep_target':
            case 'keep_match':
                return 'text-blue-600 bg-blue-100';
            case 'manual_review':
                return 'text-yellow-600 bg-yellow-100';
            default:
                return 'text-gray-600 bg-gray-100';
        }
    }

    function formatFileSize(bytes: number): string {
        if (bytes < 1024) return bytes + ' B';
        if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
        if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
        return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
    }

    function formatDimensions(width: number | null, height: number | null): string {
        if (width && height) {
            return `${width} × ${height}`;
        }
        return 'Unknown';
    }
</script>

<div class="space-y-4">
    <!-- Confidence Score -->
    <div class="bg-surface-100 p-4 rounded-lg">
        <div class="flex items-center justify-between mb-2">
            <h3 class="text-lg font-semibold">Confidence Score</h3>
            <div class="text-2xl font-bold text-primary-600">{match.confidence}%</div>
        </div>
        
        {#if matchDetails}
            <div class="text-sm text-surface-600 mb-3">
                {getRecommendationText(matchDetails.recommendation)}
            </div>
            
            <!-- Recommendation Badge -->
            <div class="inline-block px-3 py-1 rounded-full text-sm font-medium {getRecommendationColor(matchDetails.recommendation)}">
                {matchDetails.recommendation.replace('_', ' ').toUpperCase()}
            </div>
        {/if}
    </div>

    <!-- Image Comparison -->
    <div class="grid grid-cols-2 gap-4">
        <!-- Target Image -->
        <div class="bg-surface-100 p-4 rounded-lg">
            <h4 class="font-medium mb-2">Target Image</h4>
            <div class="space-y-2 text-sm">
                <div><strong>Size:</strong> {formatFileSize(match.target_filesize)}</div>
                <div><strong>Dimensions:</strong> {formatDimensions(match.target_width, match.target_height)}</div>
                <div><strong>Filename:</strong> {match.target_filename}</div>
            </div>
        </div>

        <!-- Match Image -->
        <div class="bg-surface-100 p-4 rounded-lg">
            <h4 class="font-medium mb-2">Match Image</h4>
            <div class="space-y-2 text-sm">
                <div><strong>Size:</strong> {formatFileSize(match.match_filesize)}</div>
                <div><strong>Dimensions:</strong> {formatDimensions(match.match_width, match.match_height)}</div>
                <div><strong>Filename:</strong> {match.match_filename}</div>
            </div>
        </div>
    </div>

    <!-- Confidence Breakdown -->
    {#if matchDetails}
        <div class="bg-surface-100 p-4 rounded-lg">
            <h4 class="font-medium mb-3">Confidence Breakdown</h4>
            <div class="space-y-3">
                <!-- Hash Similarity -->
                <div class="flex justify-between items-center">
                    <span class="text-sm">Hash Similarity</span>
                    <div class="flex items-center space-x-2">
                        <div class="w-24 bg-surface-200 rounded-full h-2">
                            <div class="bg-blue-500 h-2 rounded-full" style="width: {matchDetails.breakdown.hash_score / 40 * 100}%"></div>
                        </div>
                        <span class="text-sm font-medium">{matchDetails.breakdown.hash_score}/40</span>
                    </div>
                </div>

                <!-- Size Similarity -->
                <div class="flex justify-between items-center">
                    <span class="text-sm">Size Similarity</span>
                    <div class="flex items-center space-x-2">
                        <div class="w-24 bg-surface-200 rounded-full h-2">
                            <div class="bg-green-500 h-2 rounded-full" style="width: {matchDetails.breakdown.size_score / 20 * 100}%"></div>
                        </div>
                        <span class="text-sm font-medium">{matchDetails.breakdown.size_score}/20</span>
                    </div>
                </div>

                <!-- Dimension Similarity -->
                <div class="flex justify-between items-center">
                    <span class="text-sm">Dimension Similarity</span>
                    <div class="flex items-center space-x-2">
                        <div class="w-24 bg-surface-200 rounded-full h-2">
                            <div class="bg-purple-500 h-2 rounded-full" style="width: {matchDetails.breakdown.dimension_score / 20 * 100}%"></div>
                        </div>
                        <span class="text-sm font-medium">{matchDetails.breakdown.dimension_score}/20</span>
                    </div>
                </div>

                <!-- Pixel Similarity -->
                <div class="flex justify-between items-center">
                    <span class="text-sm">Pixel Similarity</span>
                    <div class="flex items-center space-x-2">
                        <div class="w-24 bg-surface-200 rounded-full h-2">
                            <div class="bg-orange-500 h-2 rounded-full" style="width: {matchDetails.breakdown.pixel_score / 15 * 100}%"></div>
                        </div>
                        <span class="text-sm font-medium">{matchDetails.breakdown.pixel_score}/15</span>
                    </div>
                </div>

                <!-- Name Similarity -->
                <div class="flex justify-between items-center">
                    <span class="text-sm">Name Similarity</span>
                    <div class="flex items-center space-x-2">
                        <div class="w-24 bg-surface-200 rounded-full h-2">
                            <div class="bg-red-500 h-2 rounded-full" style="width: {matchDetails.breakdown.name_score / 5 * 100}%"></div>
                        </div>
                        <span class="text-sm font-medium">{matchDetails.breakdown.name_score}/5</span>
                    </div>
                </div>
            </div>

            <!-- Detailed Metrics -->
            <div class="mt-4 pt-4 border-t border-surface-200">
                <div class="grid grid-cols-2 gap-4 text-xs text-surface-600">
                    <div>
                        <strong>Hash Distance:</strong> {matchDetails.breakdown.hash_distance}
                    </div>
                    <div>
                        <strong>Size Ratio:</strong> {(matchDetails.breakdown.size_ratio * 100).toFixed(1)}%
                    </div>
                    <div>
                        <strong>Dimension Ratio:</strong> {(matchDetails.breakdown.dimension_ratio * 100).toFixed(1)}%
                    </div>
                    <div>
                        <strong>Name Similarity:</strong> {(matchDetails.breakdown.name_similarity * 100).toFixed(1)}%
                    </div>
                </div>
            </div>
        </div>
    {/if}
</div> 