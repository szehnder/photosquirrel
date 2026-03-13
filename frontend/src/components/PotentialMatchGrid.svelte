<script lang="ts">
    import { models } from '../../wailsjs/go/models';
    import { app } from '../../wailsjs/go/models';
    import DuplicateMatchesTabulator from './DuplicateMatchesTabulator.svelte';
    import FlagButton from './FlagButton.svelte';
    import { onMount } from 'svelte';

    export let matches: models.PotentialMatchDetails[] = [];
    export let clusters: app.ClusterSummary[] = [];
    export let useClustering: boolean = false;
    export let onMatchClick: (match: models.PotentialMatchDetails) => void;
    export let onClusterClick: ((cluster: app.ClusterSummary) => void) | undefined = undefined;
    export let loading: boolean = false;
    export let clusterDetails: app.ClusterDetails | null = null;
    export let onArchiveCluster: ((selectedImageIds: number[]) => void) | undefined = undefined;

    // State for selected row in master-detail layout
    let selectedClusterId: number | null = null;
    let selectedImagesToKeep: number[] = [];

    function handleClusterClickInternal(cluster: app.ClusterSummary) {
        selectedClusterId = cluster.cluster_id;
        if (onClusterClick) {
            onClusterClick(cluster);
        }
    }

    // Auto-select first cluster on mount, or re-select when the current selection is
    // no longer in the list (e.g. after a cluster is archived and the list refreshes).
    $: {
        if (!clusters || clusters.length === 0) {
            selectedClusterId = null;
        } else {
            const isCurrentValid = selectedClusterId != null &&
                clusters.some(c => c.cluster_id === selectedClusterId);
            if (!isCurrentValid) {
                selectedClusterId = clusters[0].cluster_id;
                if (onClusterClick) {
                    onClusterClick(clusters[0]);
                }
            }
        }
    }

    // When clusterDetails changes, initialize selection with recommended image
    $: if (clusterDetails && clusterDetails.recommended_id) {
        selectedImagesToKeep = [clusterDetails.recommended_id];
    }

    function toggleImageSelection(imageId: number) {
        if (selectedImagesToKeep.includes(imageId)) {
            // Don't allow deselecting if it's the only one selected
            if (selectedImagesToKeep.length > 1) {
                selectedImagesToKeep = selectedImagesToKeep.filter(id => id !== imageId);
            }
        } else {
            selectedImagesToKeep = [...selectedImagesToKeep, imageId];
        }
    }

    function handleArchive() {
        if (onArchiveCluster && selectedImagesToKeep.length > 0) {
            onArchiveCluster(selectedImagesToKeep);
        }
    }

    function formatFileSize(bytes: number): string {
        if (bytes < 1024) return bytes + ' B';
        if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
        if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
        return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
    }

    // Old column definitions - no longer needed with AG Grid
    /*const clusterColumns = [
        {
            id: 'representativeImage',
            header: 'Image',
            accessorKey: 'representative_thumbnail',
            size: 100,
            cell: info => {
                const row = info.row.original;
                const thumbnail = (row as any).representative_thumbnail || '';

                return `
                    <div class="relative flex items-center justify-center">
                        <div class="thumbnail-wrapper">
                            <img src="data:image/jpeg;base64,${thumbnail}" alt="Representative" class="thumbnail-img" />
                        </div>
                    </div>
                `;
            }
        },
        {
            id: 'clusterSize',
            header: 'Group Size',
            accessorKey: 'size',
            size: 100,
            cell: info => {
                const size = info.getValue() as number;
                return `
                    <div class="photo-stack-container">
                        <div class="photo-stack">
                            <svg class="stack-icon stack-back" viewBox="0 0 24 24" fill="currentColor">
                                <path d="M4 6h16v12H4z"/>
                            </svg>
                            <svg class="stack-icon stack-middle" viewBox="0 0 24 24" fill="currentColor">
                                <path d="M4 6h16v12H4z"/>
                            </svg>
                            <svg class="stack-icon stack-front" viewBox="0 0 24 24" fill="currentColor">
                                <path d="M3 3h18v18H3z"/>
                                <path fill="white" opacity="0.3" d="M6 6h12v8H6z"/>
                            </svg>
                            <div class="photo-count-badge">${size}</div>
                        </div>
                    </div>
                `;
            }
        },
        {
            id: 'confidence',
            header: 'Similarity',
            accessorKey: 'confidence',
            size: 60,
            cell: info => {
                const confidence = info.getValue() as number;
                return `${(confidence * 100).toFixed(0)}%`;
            }
        }
    ] as ColumnDef<DisplayRow>[];

    const matchColumns = [
        {
            id: 'sourceImage',
            header: 'Source Image',
            accessorKey: 'target_base64',
            size: 100,
            cell: info => {
                const match = info.row.original as models.PotentialMatchDetails;
                const isSelected = match.selected_image_id === match.target_id;
                const isMoved = match.moved_image_id === match.target_id;

                return `
                    <div class="relative flex items-center justify-center">
                        <div class="thumbnail-wrapper">
                            <img src="data:image/jpeg;base64,${info.getValue()}" alt="Source Image" class="thumbnail-img" />
                        </div>
                        ${isSelected ? '<div class="absolute top-0 right-0 bg-green-500 text-white rounded-full p-1"><svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"></path></svg></div>' : ''}
                        ${isMoved ? '<div class="absolute top-0 left-0 bg-orange-500 text-white rounded-full p-1"><svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M3 17a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zM6.293 6.707a1 1 0 010-1.414l3-3a1 1 0 011.414 0l3 3a1 1 0 01-1.414 1.414L11 5.414V13a1 1 0 11-2 0V5.414L7.707 6.707a1 1 0 01-1.414 0z" clip-rule="evenodd"></path></svg></div>' : ''}
                    </div>
                `;
            }
        },
        {
            id: 'targetImage',
            header: 'Target Image',
            accessorKey: 'match_base64',
            size: 100,
            cell: info => {
                const match = info.row.original as models.PotentialMatchDetails;
                const isSelected = match.selected_image_id === match.match_id;
                const isMoved = match.moved_image_id === match.match_id;

                return `
                    <div class="relative flex items-center justify-center">
                        <div class="thumbnail-wrapper">
                            <img src="data:image/jpeg;base64,${info.getValue()}" alt="Target Image" class="thumbnail-img" />
                        </div>
                        ${isSelected ? '<div class="absolute top-0 right-0 bg-green-500 text-white rounded-full p-1"><svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"></path></svg></div>' : ''}
                        ${isMoved ? '<div class="absolute top-0 left-0 bg-orange-500 text-white rounded-full p-1"><svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M3 17a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zM6.293 6.707a1 1 0 010-1.414l3-3a1 1 0 011.414 0l3 3a1 1 0 01-1.414 1.414L11 5.414V13a1 1 0 11-2 0V5.414L7.707 6.707a1 1 0 01-1.414 0z" clip-rule="evenodd"></path></svg></div>' : ''}
                    </div>
                `;
            }
        },
        {
            id: 'confidence',
            header: 'Confidence',
            accessorKey: 'confidence',
            size: 60,
            cell: info => {
                return `${info.getValue()}%`;
            }
        },
        {
            id: 'targetStatus',
            header: 'Target Status',
            accessorKey: 'target_status',
            size: 90,
            cell: info => {
                const status = info.getValue() as string;
                return status ? status.charAt(0).toUpperCase() + status.slice(1) : '';
            }
        },
        {
            id: 'matchStatus',
            header: 'Match Status',
            accessorKey: 'match_status',
            size: 90,
            cell: info => {
                const status = info.getValue() as string;
                return status ? status.charAt(0).toUpperCase() + status.slice(1) : '';
            }
        }
    */ // End of old column definitions

</script>

<div class="master-detail-container">
    <!-- Left side: Table -->
    <div class="master-panel">
        <DuplicateMatchesTabulator
            clusters={useClustering ? clusters : []}
            onClusterClick={handleClusterClickInternal}
            selectedClusterId={selectedClusterId}
            loading={loading}
        />
    </div>

    <!-- Right side: Detail Panel -->
    <div class="detail-panel">
        {#if !selectedClusterId}
            <!-- Empty state -->
            <div class="detail-empty-state">
                <svg class="empty-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
                </svg>
                <h3 class="empty-title">No Group Selected</h3>
                <p class="empty-text">Select an image group from the list to review duplicates</p>
            </div>
        {:else if !clusterDetails}
            <!-- Loading state -->
            <div class="detail-empty-state">
                <div class="loading-spinner">
                    <svg class="spinner-icon" viewBox="0 0 50 50">
                        <circle class="spinner-path" cx="25" cy="25" r="20" fill="none" stroke-width="4"></circle>
                    </svg>
                </div>
                <p class="loading-text">Loading cluster details...</p>
            </div>
        {:else}
            <!-- Cluster details view -->
            <div class="detail-content-wrapper">
                <!-- Header -->
                <div class="detail-header">
                    <div>
                        <h2 class="detail-title">
                            Group {clusterDetails.cluster_id} - {clusterDetails.members.length} Images
                        </h2>
                        <p class="detail-subtitle">
                            Click images to select which ones to keep (at least 1 required)
                        </p>
                    </div>
                </div>

                <!-- Body with scrollable images -->
                <div class="detail-body">
                    <div class="cluster-images-grid">
                        {#each clusterDetails.members.sort((a, b) => b.ID === clusterDetails.recommended_id ? 1 : a.ID === clusterDetails.recommended_id ? -1 : 0) as image}
                            {@const isRecommended = image.ID === clusterDetails.recommended_id}
                            {@const isSelected = selectedImagesToKeep.includes(image.ID)}
                            {@const resolution = image.width && image.height ? `${image.width}×${image.height}` : 'Unknown'}
                            {@const megapixels = image.width && image.height ? ((image.width * image.height) / 1000000).toFixed(1) + 'MP' : ''}
                            {@const hasExif = image.exif_data && image.exif_data.length > 0}

                            <button
                                class="cluster-image-card {isRecommended ? 'recommended' : ''} {isSelected && !isRecommended ? 'selected-only' : ''}"
                                on:click={() => toggleImageSelection(image.ID)}
                            >
                                <!-- Badge Container -->
                                <div class="cluster-image-badge-container">
                                    {#if isRecommended}
                                        <div class="cluster-image-badge recommended">
                                            <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                                                <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/>
                                            </svg>
                                            RECOMMENDED
                                        </div>
                                    {/if}
                                </div>

                                <!-- Image Thumbnail -->
                                <div class="cluster-image-thumbnail {isRecommended ? 'recommended' : ''}">
                                    {#if image.thumbnail_base64}
                                        <img
                                            src="data:image/jpeg;base64,{image.thumbnail_base64}"
                                            alt={image.filename}
                                            class="w-full h-full object-cover"
                                        />
                                    {:else}
                                        <span class="cluster-no-thumbnail">No thumbnail</span>
                                    {/if}

                                    <!-- Selection Checkmark Overlay -->
                                    {#if isSelected}
                                        <div class="selection-checkmark-overlay">
                                            <div class="selection-checkmark-circle">
                                                <svg class="selection-checkmark-icon" fill="currentColor" viewBox="0 0 20 20">
                                                    <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
                                                </svg>
                                            </div>
                                        </div>
                                    {/if}

                                    <!-- Flag Button -->
                                    <div class="cluster-flag-button-container" on:click|stopPropagation>
                                        <div class="cluster-flag-button-wrapper">
                                            <FlagButton imageFileId={image.ID} size="md" />
                                        </div>
                                    </div>
                                </div>

                                <!-- Filename -->
                                <div class="cluster-image-filename" title={image.filename}>
                                    {image.filename}
                                </div>

                                <!-- Quality Metrics -->
                                <div class="cluster-image-metrics">
                                    <div class="cluster-metric">
                                        <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"/>
                                        </svg>
                                        <span>{resolution}</span>
                                        {#if megapixels}
                                            <span class="cluster-metric-separator">•</span>
                                            <span>{megapixels}</span>
                                        {/if}
                                    </div>

                                    <div class="cluster-metric">
                                        <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z"/>
                                        </svg>
                                        <span>{formatFileSize(image.file_size)}</span>
                                    </div>

                                    {#if hasExif}
                                        <div class="cluster-metric exif">
                                            <svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
                                                <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
                                            </svg>
                                            <span>Has EXIF</span>
                                        </div>
                                    {/if}
                                </div>
                            </button>
                        {/each}
                    </div>
                </div>

                <!-- Footer with actions -->
                <div class="detail-footer">
                    <div class="detail-legend">
                        <span class="legend-item">
                            <svg class="legend-icon star-icon" fill="currentColor" viewBox="0 0 20 20">
                                <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"/>
                            </svg>
                            Green = Recommended
                        </span>
                        <span class="legend-item">
                            <svg class="legend-icon check-icon" fill="currentColor" viewBox="0 0 20 20">
                                <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
                            </svg>
                            Checkmark = Selected
                        </span>
                    </div>
                    <button
                        class="archive-button"
                        on:click={handleArchive}
                        disabled={selectedImagesToKeep.length === 0}
                    >
                        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 8h14M5 8a2 2 0 110-4h14a2 2 0 110 4M5 8v10a2 2 0 002 2h10a2 2 0 002-2V8m-9 4h4"/>
                        </svg>
                        Keep Selected ({selectedImagesToKeep.length}) & Archive Others
                    </button>
                </div>
            </div>
        {/if}
    </div>
</div>

<style>
    /* Master-detail layout */
    .master-detail-container {
        display: flex;
        gap: 1rem;
        min-height: 500px;
        margin-bottom: 2rem;
    }

    .master-panel {
        flex-shrink: 0;
        overflow: hidden;
    }

    .detail-panel {
        flex: 1;
        background: white;
        border-radius: 0.5rem;
        box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
        border: 1px solid #e5e7eb;
        overflow: hidden;
        min-width: 400px;
    }

    :global(.dark-theme) .detail-panel {
        background: #1a1a1a;
        border-color: #404040;
    }

    .detail-empty-state {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        height: 100%;
        padding: 4rem 2rem;
        text-align: center;
    }

    .empty-icon {
        width: 4rem;
        height: 4rem;
        color: #9ca3af;
        margin-bottom: 1rem;
    }

    :global(.dark-theme) .empty-icon {
        color: #6b7280;
    }

    .empty-title {
        font-size: 1.125rem;
        font-weight: 600;
        color: #374151;
        margin-bottom: 0.5rem;
    }

    :global(.dark-theme) .empty-title {
        color: #d1d5db;
    }

    .empty-text {
        font-size: 0.875rem;
        color: #6b7280;
        max-width: 20rem;
    }

    :global(.dark-theme) .empty-text {
        color: #9ca3af;
    }

    .detail-content {
        padding: 2rem;
    }

    .detail-placeholder {
        color: #6b7280;
        font-size: 0.875rem;
    }

    :global(.dark-theme) .detail-placeholder {
        color: #9ca3af;
    }

    /* Legacy container styles (may not be used anymore) */
    .match-grid-container {
        background: white;
        border-radius: 0.5rem;
        box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
        border: 1px solid #e5e7eb;
        overflow: hidden;
        margin-top: 0;
        margin-bottom: 2rem;
        /* Subtle background tint for duplicates/clusters */
        background: linear-gradient(to bottom, #fef3c7 0%, white 15%);
    }

    :global(.dark-theme) .match-grid-container {
        background: linear-gradient(to bottom, #1e3a28 0%, #1a1a1a 15%);
        border-color: #404040;
    }

    /* Thumbnail styling - ensure consistent size */
    :global(.thumbnail-wrapper) {
        width: 80px;
        height: 80px;
        display: flex;
        align-items: center;
        justify-content: center;
        background: #f3f4f6;
        border-radius: 0;
        border: 1px solid #e5e7eb;
        overflow: hidden;
        flex-shrink: 0;
        margin: 0;
    }

    :global(.dark-theme .thumbnail-wrapper) {
        background: #2d2d2d;
        border-color: #404040;
    }

    :global(.thumbnail-img) {
        width: 100%;
        height: 100%;
        object-fit: cover;
        display: block;
    }

    /* Loading overlay */
    .loading-overlay {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        padding: 4rem 2rem;
        background: white;
        border-radius: 0.5rem;
        min-height: 300px;
    }

    :global(.dark-theme) .loading-overlay {
        background: #1a1a1a;
    }

    .loading-spinner {
        width: 64px;
        height: 64px;
        margin-bottom: 1.5rem;
    }

    .spinner-icon {
        animation: rotate 2s linear infinite;
        width: 100%;
        height: 100%;
    }

    .spinner-path {
        stroke: #7c3aed;
        stroke-linecap: round;
        animation: dash 1.5s ease-in-out infinite;
    }

    :global(.dark-theme) .spinner-path {
        stroke: #8b5cf6;
    }

    @keyframes rotate {
        100% {
            transform: rotate(360deg);
        }
    }

    @keyframes dash {
        0% {
            stroke-dasharray: 1, 150;
            stroke-dashoffset: 0;
        }
        50% {
            stroke-dasharray: 90, 150;
            stroke-dashoffset: -35;
        }
        100% {
            stroke-dasharray: 90, 150;
            stroke-dashoffset: -124;
        }
    }

    .loading-text {
        color: #6b7280;
        font-size: 0.875rem;
        font-weight: 500;
        margin: 0;
    }

    :global(.dark-theme) .loading-text {
        color: #9ca3af;
    }

    /* Photo stack icon styling */
    :global(.photo-stack-container) {
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 0.5rem;
    }

    :global(.photo-stack) {
        position: relative;
        width: 48px;
        height: 48px;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    :global(.stack-icon) {
        position: absolute;
        width: 32px;
        height: 32px;
    }

    :global(.stack-back) {
        color: #9ca3af;
        transform: translate(-4px, 4px);
        opacity: 0.4;
    }

    :global(.stack-middle) {
        color: #6b7280;
        transform: translate(-2px, 2px);
        opacity: 0.6;
    }

    :global(.stack-front) {
        color: #4b5563;
        z-index: 3;
    }

    :global(.dark-theme .stack-back) {
        color: #4b5563;
    }

    :global(.dark-theme .stack-middle) {
        color: #6b7280;
    }

    :global(.dark-theme .stack-front) {
        color: #9ca3af;
    }

    :global(.photo-count-badge) {
        position: absolute;
        top: -4px;
        right: -4px;
        background: linear-gradient(135deg, #7c3aed, #6d28d9);
        color: white;
        font-size: 0.75rem;
        font-weight: 700;
        min-width: 20px;
        height: 20px;
        border-radius: 10px;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 0 6px;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
        z-index: 10;
        border: 2px solid white;
    }

    :global(.dark-theme .photo-count-badge) {
        border-color: #1a1a1a;
        background: linear-gradient(135deg, #8b5cf6, #7c3aed);
    }

    /* Row styling */
    :global(.cursor-pointer) {
        cursor: pointer;
    }

    :global(.hover\:opacity-80:hover) {
        opacity: 0.8;
    }

    :global(.transition-opacity) {
        transition: opacity 0.2s ease-in-out;
    }

    :global(.text-sm) {
        font-size: 0.875rem;
        line-height: 1.25rem;
    }

    :global(.truncate) {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    :global(img) {
        max-width: 100%;
        height: auto;
    }

    /* Constrain column widths for compact layout */
    :global(.modern-table th:nth-child(3)),
    :global(.modern-table td:nth-child(3)) {
        width: 60px;
        max-width: 60px;
        white-space: nowrap;
    }

    /* For match view with more columns */
    :global(.modern-table th:nth-child(4)),
    :global(.modern-table td:nth-child(4)),
    :global(.modern-table th:nth-child(5)),
    :global(.modern-table td:nth-child(5)) {
        width: 90px;
        max-width: 90px;
        white-space: nowrap;
    }

    /* Detail panel content styles */
    .detail-content-wrapper {
        display: flex;
        flex-direction: column;
        height: 100%;
    }

    .detail-header {
        padding: 1.5rem;
        border-bottom: 1px solid #e5e7eb;
    }

    :global(.dark-theme) .detail-header {
        border-bottom-color: #374151;
    }

    .detail-title {
        font-size: 1.25rem;
        font-weight: 700;
        color: #111827;
        margin: 0;
    }

    :global(.dark-theme) .detail-title {
        color: white;
    }

    .detail-subtitle {
        font-size: 0.875rem;
        color: #6b7280;
        margin-top: 0.25rem;
        margin-bottom: 0;
    }

    :global(.dark-theme) .detail-subtitle {
        color: #9ca3af;
    }

    .detail-body {
        flex: 1;
        overflow-y: auto;
        padding: 1.5rem;
    }

    .cluster-images-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
        gap: 1rem;
    }

    .cluster-image-card {
        border: 2px solid #e5e7eb;
        border-radius: 0.5rem;
        padding: 0.75rem;
        transition: all 0.2s;
        text-align: left;
        background: none;
        cursor: pointer;
        width: 100%;
    }

    .cluster-image-card:hover {
        box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
    }

    :global(.dark-theme) .cluster-image-card {
        border-color: #374151;
    }

    .cluster-image-card.selected-only {
        border-color: #3b82f6;
        border-width: 2px;
        background-color: #eff6ff;
        box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
    }

    :global(.dark-theme) .cluster-image-card.selected-only {
        border-color: #60a5fa;
        background-color: rgba(59, 130, 246, 0.2);
    }

    .cluster-image-card.recommended {
        border-color: #22c55e;
        border-width: 3px;
        background-color: #f0fdf4;
    }

    .cluster-image-card.recommended:hover {
        box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1);
    }

    :global(.dark-theme) .cluster-image-card.recommended {
        border-color: #4ade80;
        background-color: rgba(34, 197, 94, 0.2);
    }

    .cluster-image-card:not(.selected-only):not(.recommended):hover {
        border-color: #d1d5db;
    }

    :global(.dark-theme) .cluster-image-card:not(.selected-only):not(.recommended):hover {
        border-color: #6b7280;
    }

    .cluster-image-badge-container {
        height: 1.5rem;
        margin-bottom: 0.5rem;
    }

    .cluster-image-badge {
        display: inline-flex;
        align-items: center;
        gap: 0.25rem;
        padding: 0.25rem 0.5rem;
        border-radius: 9999px;
        font-size: 0.625rem;
        font-weight: 700;
        letter-spacing: 0.05em;
    }

    .cluster-image-badge.recommended {
        background: linear-gradient(135deg, #22c55e, #16a34a);
        color: white;
        box-shadow: 0 2px 4px rgba(34, 197, 94, 0.3);
    }

    .cluster-image-thumbnail {
        aspect-ratio: 1;
        background-color: #f3f4f6;
        border-radius: 0.25rem;
        margin-bottom: 0.5rem;
        display: flex;
        align-items: center;
        justify-content: center;
        overflow: hidden;
        position: relative;
    }

    :global(.dark-theme) .cluster-image-thumbnail {
        background-color: #374151;
    }

    .cluster-no-thumbnail {
        color: #9ca3af;
        font-size: 0.75rem;
    }

    .selection-checkmark-overlay {
        position: absolute;
        inset: 0;
        background-color: rgba(59, 130, 246, 0.2);
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .selection-checkmark-circle {
        background: linear-gradient(135deg, #3b82f6, #2563eb);
        border-radius: 9999px;
        width: 3rem;
        height: 3rem;
        display: flex;
        align-items: center;
        justify-content: center;
        box-shadow: 0 10px 25px rgba(59, 130, 246, 0.4);
        border: 3px solid white;
    }

    :global(.dark-theme) .selection-checkmark-circle {
        border-color: #1f2937;
    }

    .selection-checkmark-icon {
        width: 2rem;
        height: 2rem;
        color: white;
    }

    .cluster-flag-button-container {
        position: absolute;
        top: 0.5rem;
        right: 0.5rem;
        z-index: 10;
    }

    .cluster-flag-button-wrapper {
        background-color: rgba(255, 255, 255, 0.9);
        border-radius: 50%;
        padding: 0;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.25);
        transition: all 0.2s ease;
        border: 2px solid rgba(0, 0, 0, 0.08);
        display: flex;
        align-items: center;
        justify-content: center;
        width: 1.75rem;
        height: 1.75rem;
    }

    .cluster-flag-button-wrapper:hover {
        background-color: rgba(255, 255, 255, 1);
        transform: scale(1.1);
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
        border-color: rgba(251, 191, 36, 0.3);
    }

    :global(.dark-theme) .cluster-flag-button-wrapper {
        background-color: rgba(31, 41, 55, 0.9);
        border-color: rgba(255, 255, 255, 0.15);
    }

    :global(.dark-theme) .cluster-flag-button-wrapper:hover {
        background-color: rgba(31, 41, 55, 1);
        border-color: rgba(251, 191, 36, 0.3);
    }

    .cluster-flag-button-wrapper :global(.flag-button) {
        padding: 0;
        width: 100%;
        height: 100%;
        border-radius: 50%;
    }

    .cluster-flag-button-wrapper :global(.flag-button svg) {
        width: 1.25rem;
        height: 1.25rem;
    }

    .cluster-image-filename {
        font-size: 0.75rem;
        font-weight: 500;
        color: #374151;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        margin-bottom: 0.25rem;
    }

    :global(.dark-theme) .cluster-image-filename {
        color: #d1d5db;
    }

    .cluster-image-metrics {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .cluster-metric {
        display: flex;
        align-items: center;
        gap: 0.25rem;
        font-size: 0.75rem;
        color: #6b7280;
    }

    :global(.dark-theme) .cluster-metric {
        color: #9ca3af;
    }

    .cluster-metric.exif {
        color: #16a34a;
    }

    :global(.dark-theme) .cluster-metric.exif {
        color: #4ade80;
    }

    .cluster-metric-separator {
        color: #9ca3af;
    }

    .detail-footer {
        padding: 1.5rem;
        border-top: 1px solid #e5e7eb;
    }

    :global(.dark-theme) .detail-footer {
        border-top-color: #374151;
    }

    .detail-legend {
        font-size: 0.875rem;
        color: #6b7280;
        margin-bottom: 1rem;
        display: flex;
        flex-wrap: wrap;
        gap: 1rem;
    }

    :global(.dark-theme) .detail-legend {
        color: #9ca3af;
    }

    .legend-item {
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .legend-icon {
        width: 1rem;
        height: 1rem;
    }

    .legend-icon.star-icon {
        color: #22c55e;
    }

    .legend-icon.check-icon {
        color: #3b82f6;
    }

    .archive-button {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 0.5rem;
        padding: 0.625rem 1rem;
        background: linear-gradient(135deg, #7c3aed, #6d28d9);
        color: white;
        border: none;
        border-radius: 0.375rem;
        font-size: 0.813rem;
        font-weight: 600;
        cursor: pointer;
        transition: all 0.2s;
        box-shadow: 0 2px 4px rgba(124, 58, 237, 0.3);
        width: 100%;
        white-space: nowrap;
    }

    .archive-button svg {
        width: 1rem;
        height: 1rem;
        flex-shrink: 0;
    }

    .archive-button:hover:not(:disabled) {
        background: linear-gradient(135deg, #6d28d9, #5b21b6);
        box-shadow: 0 4px 6px rgba(124, 58, 237, 0.4);
        transform: translateY(-1px);
    }

    .archive-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }
</style> 