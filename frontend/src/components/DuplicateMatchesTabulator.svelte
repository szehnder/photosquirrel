<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { TabulatorFull as Tabulator } from 'tabulator-tables';
    import 'tabulator-tables/dist/css/tabulator.min.css';
    import type { ColumnDefinition, RowComponent } from 'tabulator-tables';
    import { models } from '../../wailsjs/go/models';
    import { app } from '../../wailsjs/go/models';

    export let clusters: app.ClusterSummary[] = [];
    export let onClusterClick: ((cluster: app.ClusterSummary) => void) | undefined = undefined;
    export let selectedClusterId: number | null = null;
    export let loading: boolean = false;

    let tabulator: Tabulator;
    let tableContainer: HTMLElement;
    let currentPage = 1;
    let totalPages = 1;
    let pageSize = 10;
    let isInitialized = false;

    // Column definitions for Tabulator
    const columns: ColumnDefinition[] = [
        {
            title: '',
            field: 'representative_thumbnail',
            width: 90,
            resizable: false,
            headerSort: false,
            formatter: (cell) => {
                const thumbnail = cell.getValue() || '';
                return `
                    <div style="display: flex; align-items: center; justify-content: center; height: 100%; padding: 0;">
                        <img src="data:image/jpeg;base64,${thumbnail}"
                             alt="Representative"
                             style="width: 80px; height: 80px; object-fit: cover; display: block; border-radius: 0;" />
                    </div>
                `;
            }
        },
        {
            title: 'Size',
            field: 'size',
            width: 70,
            resizable: false,
            headerSort: true,
            formatter: (cell) => {
                const size = cell.getValue();
                return `
                    <div style="display: flex; align-items: center; justify-content: center; height: 100%; position: relative;">
                        <div style="position: relative; width: 40px; height: 40px; display: flex; align-items: center; justify-content: center;">
                            <svg style="position: absolute; width: 28px; height: 28px; color: #9ca3af; transform: translate(-3px, 3px); opacity: 0.4;" viewBox="0 0 24 24" fill="currentColor">
                                <rect x="2" y="4" width="20" height="16" rx="2"/>
                            </svg>
                            <svg style="position: absolute; width: 28px; height: 28px; color: #6b7280; transform: translate(-1.5px, 1.5px); opacity: 0.6;" viewBox="0 0 24 24" fill="currentColor">
                                <rect x="2" y="4" width="20" height="16" rx="2"/>
                            </svg>
                            <svg style="position: absolute; width: 28px; height: 28px; color: #4b5563; z-index: 3;" viewBox="0 0 24 24" fill="currentColor">
                                <rect x="2" y="4" width="20" height="16" rx="2"/>
                            </svg>
                            <div style="position: absolute; top: -4px; right: -6px; background: linear-gradient(135deg, #7c3aed, #6d28d9); color: white; font-size: 11px; font-weight: 700; min-width: 20px; height: 20px; border-radius: 10px; display: flex; align-items: center; justify-content: center; padding: 0 6px; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2); z-index: 10; border: 2px solid white;">
                                ${size}
                            </div>
                        </div>
                    </div>
                `;
            }
        },
        {
            title: '%',
            field: 'confidence',
            width: 60,
            resizable: false,
            headerSort: true,
            formatter: (cell) => {
                const confidence = cell.getValue();
                return `<div style="display: flex; align-items: center; justify-content: center; height: 100%; font-size: 13px; font-weight: 600;">${(confidence * 100).toFixed(0)}%</div>`;
            }
        }
    ];

    function updatePaginationState() {
        if (!tabulator) return;
        currentPage = tabulator.getPage();
        totalPages = tabulator.getPageMax();
    }

    function goToNextPage() {
        if (tabulator) {
            tabulator.nextPage();
            updatePaginationState();
        }
    }

    function goToPreviousPage() {
        if (tabulator) {
            tabulator.previousPage();
            updatePaginationState();
        }
    }

    function goToFirstPage() {
        if (tabulator) {
            tabulator.setPage(1);
            updatePaginationState();
        }
    }

    function goToLastPage() {
        if (tabulator) {
            tabulator.setPage(tabulator.getPageMax());
            updatePaginationState();
        }
    }

    function changePageSize(newSize: number) {
        if (tabulator) {
            pageSize = newSize;
            tabulator.setPageSize(newSize);
            updatePaginationState();
        }
    }

    onMount(() => {
        if (!tableContainer) {
            console.error('tableContainer is not defined!');
            return;
        }

        try {
            tabulator = new Tabulator(tableContainer, {
                data: [],
                columns: columns,
                layout: 'fitColumns',
                pagination: true,
                paginationMode: 'local',
                paginationSize: pageSize,
                paginationCounter: 'rows',
                maxHeight: '100%',
                rowHeight: 88,
                headerHeight: 36,
                selectable: false,
                rowFormatter: (row: RowComponent) => {
                    // This runs initially, but we'll update manually later
                },
                rowClick: (e, row) => {
                    // This is defined but the event listener below is what actually works
                }
            });

            // Wait for Tabulator to be fully ready
            tabulator.on('tableBuilt', () => {
                isInitialized = true;
                if (clusters && clusters.length > 0) {
                    tabulator.setData(clusters).then(() => {
                        updatePaginationState();
                        updateRowSelection();
                    });
                }
            });

            // Add rowClick event listener after table is built
            tabulator.on('rowClick', (e, row) => {
                const cluster = row.getData() as app.ClusterSummary;
                if (onClusterClick) {
                    onClusterClick(cluster);
                }
                setTimeout(() => updateRowSelection(), 50);
            });

        } catch (error) {
            console.error('Error initializing Tabulator:', error);
        }
    });

    // Update table data when clusters change
    $: if (tabulator && isInitialized && clusters) {
        tabulator.setData(clusters).then(() => {
            updatePaginationState();
            updateRowSelection();
        });
    }

    // Update row selection when selectedClusterId changes
    $: if (tabulator && isInitialized) {
        const _id = selectedClusterId;
        updateRowSelection();
    }

    function updateRowSelection() {
        if (!tabulator || !isInitialized) return;

        setTimeout(() => {
            const rows = tabulator.getRows();
            rows.forEach(row => {
                const data = row.getData() as app.ClusterSummary;
                const element = row.getElement();

                if (selectedClusterId && data.cluster_id === selectedClusterId) {
                    element.classList.add('tabulator-row-selected-custom');
                } else {
                    element.classList.remove('tabulator-row-selected-custom');
                }
            });
        }, 0);
    }

    onDestroy(() => {
        if (tabulator) {
            tabulator.destroy();
        }
    });
</script>

<div class="duplicate-matches-grid-wrapper">
    {#if loading}
        <div class="loading-overlay">
            <div class="loading-spinner">
                <svg class="spinner-icon" viewBox="0 0 50 50">
                    <circle class="spinner-path" cx="25" cy="25" r="20" fill="none" stroke-width="4"></circle>
                </svg>
            </div>
            <p class="loading-text">Loading duplicate matches...</p>
        </div>
    {/if}
    <!-- Table is always kept in DOM so Tabulator stays attached across loading cycles -->
    <div class="grid-with-pagination" class:hidden={loading}>
        <div bind:this={tableContainer} class="duplicate-matches-grid"></div>
        <div class="custom-pagination">
                <div class="pagination-row">
                    <span class="page-size-label">Per page:</span>
                    <button
                        class="page-size-btn"
                        class:active={pageSize === 5}
                        on:click={() => changePageSize(5)}
                    >
                        5
                    </button>
                    <button
                        class="page-size-btn"
                        class:active={pageSize === 10}
                        on:click={() => changePageSize(10)}
                    >
                        10
                    </button>
                    <button
                        class="page-size-btn"
                        class:active={pageSize === 20}
                        on:click={() => changePageSize(20)}
                    >
                        20
                    </button>
                </div>
                <div class="pagination-row">
                    <button
                        class="pagination-btn"
                        on:click={goToFirstPage}
                        disabled={currentPage === 1}
                        title="First page"
                    >
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M11 17l-5-5 5-5M18 17l-5-5 5-5"/>
                        </svg>
                    </button>
                    <button
                        class="pagination-btn"
                        on:click={goToPreviousPage}
                        disabled={currentPage === 1}
                        title="Previous page"
                    >
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M15 18l-6-6 6-6"/>
                        </svg>
                    </button>
                    <span class="pagination-info">{currentPage} / {totalPages}</span>
                    <button
                        class="pagination-btn"
                        on:click={goToNextPage}
                        disabled={currentPage === totalPages}
                        title="Next page"
                    >
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M9 18l6-6-6-6"/>
                        </svg>
                    </button>
                    <button
                        class="pagination-btn"
                        on:click={goToLastPage}
                        disabled={currentPage === totalPages}
                        title="Last page"
                    >
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M13 17l5-5-5-5M6 17l5-5-5-5"/>
                        </svg>
                    </button>
                </div>
            </div>
        </div>
</div>

<style>
    .duplicate-matches-grid-wrapper {
        width: 220px;
        height: 600px;
        position: relative;
        flex-shrink: 0;
    }

    .hidden {
        display: none;
    }

    .grid-with-pagination {
        width: 100%;
        height: 100%;
        display: flex;
        flex-direction: column;
    }

    .duplicate-matches-grid {
        width: 100%;
        flex: 1;
        min-height: 0;
    }

    .custom-pagination {
        width: 100%;
        height: 56px;
        background-color: #fef3c7;
        border: 1px solid #e5e7eb;
        border-top: none;
        border-radius: 0 0 0.5rem 0.5rem;
        display: flex;
        flex-direction: column;
        flex-shrink: 0;
    }

    :global(.dark-theme) .custom-pagination {
        background-color: #1e3a28;
        border-color: #374151;
    }

    .pagination-row {
        width: 100%;
        height: 28px;
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 6px;
        padding: 0 8px;
    }

    .page-size-label {
        font-size: 10px;
        font-weight: 600;
        color: #6b7280;
        margin-right: 2px;
    }

    :global(.dark-theme) .page-size-label {
        color: #9ca3af;
    }

    .page-size-btn {
        min-width: 28px;
        height: 20px;
        padding: 0 6px;
        border: 1px solid #d1d5db;
        border-radius: 3px;
        background-color: white;
        color: #374151;
        font-size: 10px;
        font-weight: 600;
        cursor: pointer;
        transition: all 0.2s;
    }

    .page-size-btn:hover {
        background-color: #f3f4f6;
        border-color: #9ca3af;
    }

    .page-size-btn.active {
        background-color: #7c3aed;
        border-color: #7c3aed;
        color: white;
    }

    :global(.dark-theme) .page-size-btn {
        background-color: #1f2937;
        border-color: #4b5563;
        color: #9ca3af;
    }

    :global(.dark-theme) .page-size-btn:hover {
        background-color: #374151;
        border-color: #6b7280;
    }

    :global(.dark-theme) .page-size-btn.active {
        background-color: #8b5cf6;
        border-color: #8b5cf6;
        color: white;
    }

    .pagination-btn {
        width: 24px;
        height: 24px;
        padding: 0;
        border: 1px solid #d1d5db;
        border-radius: 4px;
        background-color: white;
        color: #374151;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        transition: all 0.2s;
    }

    .pagination-btn:hover:not(:disabled) {
        background-color: #f3f4f6;
        border-color: #9ca3af;
    }

    .pagination-btn:disabled {
        opacity: 0.4;
        cursor: not-allowed;
    }

    :global(.dark-theme) .pagination-btn {
        background-color: #1f2937;
        border-color: #4b5563;
        color: #9ca3af;
    }

    :global(.dark-theme) .pagination-btn:hover:not(:disabled) {
        background-color: #374151;
        border-color: #6b7280;
    }

    .pagination-info {
        font-size: 11px;
        font-weight: 600;
        color: #374151;
        min-width: 45px;
        text-align: center;
    }

    :global(.dark-theme) .pagination-info {
        color: #9ca3af;
    }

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

    /* Tabulator theme customization */
    :global(.duplicate-matches-grid .tabulator) {
        border: 1px solid #e5e7eb !important;
        border-bottom: none !important;
        border-radius: 0.5rem 0.5rem 0 0 !important;
        overflow: hidden !important;
        font-size: 13px !important;
        background: white !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator) {
        border-color: #374151 !important;
        background: #111827 !important;
    }

    /* Header styling */
    :global(.duplicate-matches-grid .tabulator-header) {
        background-color: #fef3c7 !important;
        border-bottom: 1px solid #e5e7eb !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-header) {
        background-color: #1e3a28 !important;
        border-bottom-color: #374151 !important;
    }

    :global(.duplicate-matches-grid .tabulator-col) {
        background-color: transparent !important;
        border: none !important;
    }

    :global(.duplicate-matches-grid .tabulator-col-title) {
        font-weight: 600 !important;
        font-size: 11px !important;
        color: #374151 !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-col-title) {
        color: #e5e7eb !important;
    }

    /* Cell and row styling - borderless */
    :global(.duplicate-matches-grid .tabulator-row) {
        background-color: white !important;
        border: none !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-row) {
        background-color: #111827 !important;
    }

    /* Remove gray area below rows */
    :global(.duplicate-matches-grid .tabulator-tableholder) {
        background-color: white !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-tableholder) {
        background-color: #111827 !important;
    }

    :global(.duplicate-matches-grid .tabulator-row:hover) {
        background-color: #fef3c7 !important;
        cursor: pointer !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-row:hover) {
        background-color: #1f2937 !important;
    }

    :global(.duplicate-matches-grid .tabulator-cell) {
        border: none !important;
        padding: 2px 4px !important;
    }

    /* Selected row styling */
    :global(.duplicate-matches-grid .tabulator-row-selected-custom) {
        background-color: #dbeafe !important;
        border-left: 5px solid #3b82f6 !important;
    }

    :global(.duplicate-matches-grid .tabulator-row-selected-custom .tabulator-cell) {
        background-color: #dbeafe !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-row-selected-custom) {
        background-color: rgba(59, 130, 246, 0.35) !important;
        border-left: 5px solid #60a5fa !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-row-selected-custom .tabulator-cell) {
        background-color: rgba(59, 130, 246, 0.35) !important;
    }

    :global(.duplicate-matches-grid .tabulator-row-selected-custom:hover) {
        background-color: #bfdbfe !important;
    }

    :global(.duplicate-matches-grid .tabulator-row-selected-custom:hover .tabulator-cell) {
        background-color: #bfdbfe !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-row-selected-custom:hover) {
        background-color: rgba(59, 130, 246, 0.45) !important;
    }

    :global(.dark-theme .duplicate-matches-grid .tabulator-row-selected-custom:hover .tabulator-cell) {
        background-color: rgba(59, 130, 246, 0.45) !important;
    }

    /* Remove Tabulator's default pagination footer */
    :global(.duplicate-matches-grid .tabulator-footer) {
        display: none !important;
    }
</style>
