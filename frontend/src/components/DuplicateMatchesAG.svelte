<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { createGrid, ModuleRegistry, AllEnterpriseModule } from 'ag-grid-enterprise';
    import 'ag-grid-enterprise/styles/ag-grid.css';
    import 'ag-grid-enterprise/styles/ag-theme-alpine.css';

    // Register all enterprise modules
    ModuleRegistry.registerModules([AllEnterpriseModule]);
    import type {
        ColDef,
        GridApi,
        GridOptions,
        RowClickedEvent,
        CellClickedEvent
    } from 'ag-grid-enterprise';
    import { models } from '../../wailsjs/go/models';
    import { app } from '../../wailsjs/go/models';

    export let clusters: app.ClusterSummary[] = [];
    export let onClusterClick: ((cluster: app.ClusterSummary) => void) | undefined = undefined;
    export let selectedClusterId: number | null = null;
    export let loading: boolean = false;

    let gridApi: GridApi;
    let gridContainer: HTMLElement;
    let currentPage = 1;
    let totalPages = 1;
    let totalRows = 0;
    let pageSize = 10;

    // Column definitions for AG-Grid
    const columnDefs: ColDef[] = [
        {
            headerName: '',
            field: 'representative_thumbnail',
            width: 90,
            maxWidth: 90,
            resizable: false,
            sortable: false,
            suppressMenu: true,
            cellRenderer: (params: any) => {
                const thumbnail = params.value || '';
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
            headerName: 'Size',
            field: 'size',
            width: 70,
            maxWidth: 70,
            resizable: false,
            sortable: true,
            cellRenderer: (params: any) => {
                const size = params.value;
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
            headerName: '%',
            field: 'confidence',
            width: 55,
            maxWidth: 55,
            resizable: false,
            sortable: true,
            cellRenderer: (params: any) => {
                const confidence = params.value;
                return `<div style="text-align: center;">${(confidence * 100).toFixed(0)}%</div>`;
            }
        }
    ];

    // Grid options
    let gridOptions: GridOptions;

    function handleRowClicked(event: RowClickedEvent) {
        if (onClusterClick && event.data) {
            const cluster = clusters.find(c => c.cluster_id === event.data.cluster_id);
            if (cluster) {
                onClusterClick(cluster);
            }
        }
    }

    function updatePaginationState() {
        if (!gridApi) return;
        currentPage = gridApi.paginationGetCurrentPage() + 1;
        totalPages = gridApi.paginationGetTotalPages();
        totalRows = gridApi.paginationGetRowCount();
    }

    function goToNextPage() {
        if (gridApi) {
            gridApi.paginationGoToNextPage();
            updatePaginationState();
        }
    }

    function goToPreviousPage() {
        if (gridApi) {
            gridApi.paginationGoToPreviousPage();
            updatePaginationState();
        }
    }

    function goToFirstPage() {
        if (gridApi) {
            gridApi.paginationGoToFirstPage();
            updatePaginationState();
        }
    }

    function goToLastPage() {
        if (gridApi) {
            gridApi.paginationGoToLastPage();
            updatePaginationState();
        }
    }

    function changePageSize(newSize: number) {
        if (gridApi) {
            pageSize = newSize;
            gridApi.paginationSetPageSize(newSize);
            updatePaginationState();
        }
    }

    onMount(() => {
        try {
            // Initialize grid options
            gridOptions = {
                columnDefs,
                rowData: [],
                suppressRowClickSelection: true,
                pagination: true,
                paginationPageSize: 10,
                paginationPageSizeSelector: false,
                domLayout: 'normal',
                animateRows: true,
                enableCellTextSelection: false,
                suppressPaginationPanel: true,
                defaultColDef: {
                    resizable: false,
                    sortable: true,
                    filter: false
                },
                onRowClicked: handleRowClicked,
                getRowId: (params) => params.data.cluster_id?.toString() || 'unknown',
                headerHeight: 36,
                rowHeight: 88,
                getRowClass: (params) => {
                    if (params.data && selectedClusterId && params.data.cluster_id === selectedClusterId) {
                        return 'ag-row-selected-custom';
                    }
                    return '';
                },
                popupParent: document.body
            };

            const gridResponse = createGrid(gridContainer, gridOptions);

            if (gridResponse && gridResponse.api) {
                gridApi = gridResponse.api;
                console.log('AG-Grid API created successfully');
            } else if (gridResponse) {
                gridApi = gridResponse as any;
                console.log('AG-Grid created (direct cast)');
            }

            // Add click listener to close menus when clicking outside
            const handleOutsideClick = (event: MouseEvent) => {
                if (!gridApi) return;

                const target = event.target as HTMLElement;
                const isInsideGrid = gridContainer?.contains(target);
                const isInsideMenu = target.closest('.ag-menu') !== null;
                const isInsidePopup = target.closest('.ag-popup') !== null;

                // If click is outside grid and not in any AG Grid popup/menu, close all menus
                if (!isInsideGrid && !isInsideMenu && !isInsidePopup) {
                    gridApi.hidePopupMenu();
                }
            };

            document.addEventListener('click', handleOutsideClick);

            return () => {
                document.removeEventListener('click', handleOutsideClick);
            };
        } catch (error) {
            console.error('Error initializing AG-Grid:', error);
        }
    });

    // Update row data when clusters change
    $: if (gridApi && clusters) {
        gridApi.setGridOption('rowData', clusters);
        updatePaginationState();
    }

    // Update row selection when selectedClusterId changes
    // The grid will automatically re-render due to getRowClass being re-evaluated
    $: if (gridApi && selectedClusterId !== null) {
        // Trigger a re-render by updating a grid option
        gridApi.redrawRows();
    }

    onDestroy(() => {
        if (gridApi) {
            gridApi.destroy();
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
    {:else}
        <div class="grid-with-pagination">
            <div bind:this={gridContainer} class="ag-theme-alpine duplicate-matches-grid"></div>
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
    {/if}
</div>

<style>
    .duplicate-matches-grid-wrapper {
        width: 220px;
        height: 600px;
        position: relative;
        flex-shrink: 0;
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

    /* AG Grid theme customization */
    :global(.duplicate-matches-grid.ag-theme-alpine) {
        --ag-grid-size: 3px;
        --ag-list-size: 3px;
        --ag-row-height: 88px;
        --ag-header-height: 36px;
        --ag-font-size: 13px;
        font-family: system-ui, -apple-system, sans-serif;
    }

    :global(.duplicate-matches-grid .ag-header),
    :global(.duplicate-matches-grid .ag-header-viewport),
    :global(.duplicate-matches-grid .ag-header-container) {
        background-color: #fef3c7 !important;
        background: #fef3c7 !important;
    }

    :global(.duplicate-matches-grid .ag-header) {
        border-bottom: 1px solid #e5e7eb !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-header),
    :global(.dark-theme .duplicate-matches-grid .ag-header-viewport),
    :global(.dark-theme .duplicate-matches-grid .ag-header-container) {
        background-color: #1e3a28 !important;
        background: #1e3a28 !important;
        border-bottom-color: #374151 !important;
    }

    :global(.duplicate-matches-grid .ag-header-cell) {
        padding-left: 4px !important;
        padding-right: 4px !important;
        background-color: transparent !important;
        background: transparent !important;
    }

    :global(.duplicate-matches-grid .ag-header-cell-text) {
        font-weight: 600 !important;
        font-size: 11px !important;
        color: #374151 !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-header-cell-text) {
        color: #e5e7eb !important;
    }

    :global(.duplicate-matches-grid .ag-center-cols-container),
    :global(.duplicate-matches-grid .ag-center-cols-viewport),
    :global(.duplicate-matches-grid .ag-body-viewport) {
        background-color: white !important;
        background: white !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-center-cols-container),
    :global(.dark-theme .duplicate-matches-grid .ag-center-cols-viewport),
    :global(.dark-theme .duplicate-matches-grid .ag-body-viewport) {
        background-color: #111827 !important;
        background: #111827 !important;
    }

    :global(.duplicate-matches-grid .ag-row) {
        border: none !important;
        background-color: white !important;
        background: white !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-row) {
        background-color: #111827 !important;
        background: #111827 !important;
        border: none !important;
        color: #e5e7eb !important;
    }

    :global(.duplicate-matches-grid .ag-row:hover) {
        background-color: #fef3c7 !important;
        background: #fef3c7 !important;
        cursor: pointer !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-row:hover) {
        background-color: #1f2937 !important;
        background: #1f2937 !important;
    }

    /* Selected row styling - super aggressive overrides */
    :global(.duplicate-matches-grid .ag-row.ag-row-selected-custom) {
        background-color: #dbeafe !important;
        background: #dbeafe !important;
        border: none !important;
        border-left: 5px solid #3b82f6 !important;
    }

    :global(.duplicate-matches-grid .ag-row.ag-row-selected-custom .ag-cell) {
        background-color: #dbeafe !important;
        background: #dbeafe !important;
        border: none !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-row.ag-row-selected-custom) {
        background-color: rgba(59, 130, 246, 0.35) !important;
        background: rgba(59, 130, 246, 0.35) !important;
        border: none !important;
        border-left: 5px solid #60a5fa !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-row.ag-row-selected-custom .ag-cell) {
        background-color: rgba(59, 130, 246, 0.35) !important;
        background: rgba(59, 130, 246, 0.35) !important;
        border: none !important;
    }

    :global(.duplicate-matches-grid .ag-row.ag-row-selected-custom:hover) {
        background-color: #bfdbfe !important;
        background: #bfdbfe !important;
        border: none !important;
        border-left: 5px solid #3b82f6 !important;
    }

    :global(.duplicate-matches-grid .ag-row.ag-row-selected-custom:hover .ag-cell) {
        background-color: #bfdbfe !important;
        background: #bfdbfe !important;
        border: none !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-row.ag-row-selected-custom:hover) {
        background-color: rgba(59, 130, 246, 0.45) !important;
        background: rgba(59, 130, 246, 0.45) !important;
        border: none !important;
        border-left: 5px solid #60a5fa !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-row.ag-row-selected-custom:hover .ag-cell) {
        background-color: rgba(59, 130, 246, 0.45) !important;
        background: rgba(59, 130, 246, 0.45) !important;
        border: none !important;
    }

    /* Cell styling */
    :global(.duplicate-matches-grid .ag-cell) {
        display: flex !important;
        align-items: center !important;
        padding: 2px 4px !important;
        font-size: 13px !important;
        background-color: transparent !important;
        background: transparent !important;
        color: #111827 !important;
        border: none !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-cell) {
        color: #e5e7eb !important;
        border: none !important;
    }

    :global(.duplicate-matches-grid.ag-theme-alpine) {
        background-color: white !important;
        background: white !important;
        color: #111827 !important;
    }

    :global(.dark-theme .duplicate-matches-grid.ag-theme-alpine) {
        background-color: #111827 !important;
        background: #111827 !important;
        color: #e5e7eb !important;
    }

    /* Ensure no borders on any cells */
    :global(.duplicate-matches-grid .ag-cell:first-child),
    :global(.duplicate-matches-grid .ag-cell:last-child),
    :global(.duplicate-matches-grid .ag-cell) {
        border: none !important;
    }

    /* Root container */
    :global(.duplicate-matches-grid .ag-root-wrapper) {
        border: 1px solid #e5e7eb !important;
        border-bottom: none !important;
        border-radius: 0.5rem 0.5rem 0 0 !important;
        overflow: hidden !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-root-wrapper) {
        border-color: #374151 !important;
    }

    /* Column menu styling */
    :global(.duplicate-matches-grid .ag-menu) {
        background-color: white !important;
        border: 1px solid #e5e7eb !important;
        box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06) !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-menu) {
        background-color: #1f2937 !important;
        border-color: #4b5563 !important;
    }

    :global(.duplicate-matches-grid .ag-menu-list) {
        background-color: white !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-menu-list) {
        background-color: #1f2937 !important;
    }

    :global(.duplicate-matches-grid .ag-menu-option) {
        color: #111827 !important;
        background-color: white !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-menu-option) {
        color: #e5e7eb !important;
        background-color: #1f2937 !important;
    }

    :global(.duplicate-matches-grid .ag-menu-option:hover) {
        background-color: #f3f4f6 !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-menu-option:hover) {
        background-color: #374151 !important;
    }

    :global(.duplicate-matches-grid .ag-menu-option-text) {
        color: #111827 !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-menu-option-text) {
        color: #e5e7eb !important;
    }

    :global(.duplicate-matches-grid .ag-menu-separator) {
        border-top-color: #e5e7eb !important;
    }

    :global(.dark-theme .duplicate-matches-grid .ag-menu-separator) {
        border-top-color: #4b5563 !important;
    }
</style>


