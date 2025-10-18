<script lang="ts">
    import { createColumnHelper } from '@tanstack/table-core';
    import { openMatchComparison } from '../lib/modalStore';
    import { models } from '../../wailsjs/go/models';
    import { app } from '../../wailsjs/go/models';
    import TanStackTable from './TanStackTable.svelte';
    import type { ColumnDef } from '@tanstack/table-core';

    export let matches: models.PotentialMatchDetails[] = [];
    export let clusters: app.ClusterSummary[] = [];
    export let useClustering: boolean = false;
    export let onMatchClick: (match: models.PotentialMatchDetails) => void;
    export let onClusterClick: ((cluster: app.ClusterSummary) => void) | undefined = undefined;
    export let loading: boolean = false;

    const columnHelper = createColumnHelper<models.PotentialMatchDetails>();

    // Transform clusters into a format the table can display
    type DisplayRow = models.PotentialMatchDetails | {
        cluster_id: number;
        representative_thumbnail: string;
        representative_filename: string;
        size: number;
        confidence: number;
        status: string;
        isCluster: true;
    };

    $: displayData = useClustering ? transformClustersToRows(clusters) : matches;

    function transformClustersToRows(clusters: app.ClusterSummary[]): DisplayRow[] {
        return clusters.map(cluster => ({
            cluster_id: cluster.cluster_id,
            representative_thumbnail: cluster.representative_thumbnail,
            representative_filename: cluster.representative_filename,
            size: cluster.size,
            confidence: cluster.confidence,
            status: cluster.status,
            isCluster: true
        }));
    }

    // Dynamic columns based on clustering mode
    $: columns = useClustering ? clusterColumns : matchColumns;

    const clusterColumns = [
        {
            id: 'representativeImage',
            header: 'Representative Image',
            accessorKey: 'representative_thumbnail',
            cell: info => {
                const row = info.row.original;
                const thumbnail = (row as any).representative_thumbnail || '';

                return `
                    <div class="relative flex items-center justify-center p-1">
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
            cell: info => {
                const confidence = info.getValue() as number;
                return `${(confidence * 100).toFixed(0)}%`;
            }
        },
        {
            id: 'status',
            header: 'Status',
            accessorKey: 'status',
            cell: info => {
                const status = info.getValue() as string;
                if (status === 'resolved') {
                    return `<span class="text-green-600 dark:text-green-400 font-medium">✓ Resolved</span>`;
                }
                return 'Pending';
            }
        }
    ] as ColumnDef<DisplayRow>[];

    const matchColumns = [
        {
            id: 'sourceImage',
            header: 'Source Image',
            accessorKey: 'target_base64',
            cell: info => {
                const match = info.row.original as models.PotentialMatchDetails;
                const isSelected = match.selected_image_id === match.target_id;
                const isMoved = match.moved_image_id === match.target_id;

                return `
                    <div class="relative flex items-center justify-center p-1">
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
            cell: info => {
                const match = info.row.original as models.PotentialMatchDetails;
                const isSelected = match.selected_image_id === match.match_id;
                const isMoved = match.moved_image_id === match.match_id;

                return `
                    <div class="relative flex items-center justify-center p-1">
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
            cell: info => {
                console.log('Row data:', info.row.original);
                console.log('Confidence value:', info.getValue());
                return `${info.getValue()}%`;
            }
        },
        {
            id: 'targetStatus',
            header: 'Target Status',
            accessorKey: 'target_status',
            cell: info => {
                const status = info.getValue() as string;
                return status ? status.charAt(0).toUpperCase() + status.slice(1) : '';
            }
        },
        {
            id: 'matchStatus',
            header: 'Match Status',
            accessorKey: 'match_status',
            cell: info => {
                const status = info.getValue() as string;
                return status ? status.charAt(0).toUpperCase() + status.slice(1) : '';
            }
        },
        {
            id: 'status',
            header: 'Status',
            accessorKey: 'decision_type',
            cell: info => {
                const match = info.row.original as models.PotentialMatchDetails;
                if (!match.decision_type) return 'Pending';

                switch (match.decision_type) {
                    case 'keep-original':
                        return `<span class="text-green-600 dark:text-green-400 font-medium">✓ Original Kept</span>`;
                    case 'keep-match':
                        return `<span class="text-green-600 dark:text-green-400 font-medium">✓ Match Kept</span>`;
                    case 'keep-both':
                        return `<span class="text-blue-600 dark:text-blue-400 font-medium">✓ Both Kept</span>`;
                    default:
                        return 'Pending';
                }
            }
        }
    ] as ColumnDef<DisplayRow>[];

    function handleRowClick(row: DisplayRow) {
        // If it's a cluster row, we'll need to handle it differently
        if ((row as any).isCluster) {
            console.log('Cluster clicked:', row);
            if (onClusterClick) {
                // Find the original cluster object from the transformed row
                const clusterRow = row as any;
                const originalCluster = clusters.find(c => c.cluster_id === clusterRow.cluster_id);
                if (originalCluster) {
                    onClusterClick(originalCluster);
                }
            }
        } else {
            onMatchClick(row as models.PotentialMatchDetails);
        }
    }
</script>

<div class="match-grid-container">
    {#if loading}
        <div class="loading-overlay">
            <div class="loading-spinner">
                <svg class="spinner-icon" viewBox="0 0 50 50">
                    <circle class="spinner-path" cx="25" cy="25" r="20" fill="none" stroke-width="4"></circle>
                </svg>
            </div>
            <p class="loading-text">Loading duplicate matches...</p>
        </div>
    {:else}
        <TanStackTable
            data={displayData}
            columns={columns}
            pageSize={20}
            currentPage={1}
            sortBy="confidence"
            sortOrder="desc"
            onPageChange={() => {}}
            onSort={() => {}}
            onRowClick={handleRowClick}
        />
    {/if}
</div>

<style>
    /* Make the entire grid container more polished */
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
        width: 64px;
        height: 64px;
        display: flex;
        align-items: center;
        justify-content: center;
        background: #f3f4f6;
        border-radius: 0.375rem;
        border: 1px solid #e5e7eb;
        overflow: hidden;
        flex-shrink: 0;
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
</style> 