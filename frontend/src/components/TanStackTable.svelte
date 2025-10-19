<script lang="ts" generics="T">
    import { createTable, getCoreRowModel, getSortedRowModel, getPaginationRowModel } from '@tanstack/table-core';
    import type { ColumnDef, Table, RowModel, CellContext } from '@tanstack/table-core';
    import { models } from '../../wailsjs/go/models';
    import { writable, derived } from 'svelte/store';

    export let data: T[] = [];
    export let columns: ColumnDef<T>[] = [];
    export let pageSize = 20;
    export let currentPage = 1;
    export let sortBy = 'filename';
    export let sortOrder: 'asc' | 'desc' = 'asc';

    export let onPageChange: (page: number) => void;
    export let onSort: (field: string) => void;
    export let onRowClick: (row: T) => void = () => {};
    export let selectedRow: T | null = null;

    // Create stable stores for data and columns
    let dataStore = writable<T[]>([]);
    let columnsStore = writable<ColumnDef<T>[]>([]);
    let tableStore = writable<Table<T> | null>(null);

    // Track last table configuration to avoid unnecessary re-creations
    let lastDataLength = 0;
    let lastColumnsLength = 0;
    let lastSortBy = '';
    let lastSortOrder = '';
    let lastPageSize = 0;
    let lastPageIndex = 0;

    // Update stores when props change
    $: {
        dataStore.set(data);
        columnsStore.set(columns);
    }

    // Get derived values
    const table = derived(tableStore, ($tableStore) => $tableStore);
    const rows = derived(table, ($table) => $table?.getRowModel()?.rows ?? []);
    const headerGroups = derived(table, ($table) => $table?.getHeaderGroups() ?? []);

    // Create or update table only when necessary
    $: {
        const needsRecreation =
            data.length !== lastDataLength ||
            columns.length !== lastColumnsLength ||
            sortBy !== lastSortBy ||
            sortOrder !== lastSortOrder ||
            pageSize !== lastPageSize ||
            (currentPage - 1) !== lastPageIndex ||
            !$table;

        if (needsRecreation && data.length > 0 && columns.length > 0) {
            try {
                const newTable = createTable({
                    data: data,
                    columns: columns,
                    getCoreRowModel: getCoreRowModel(),
                    getSortedRowModel: getSortedRowModel(),
                    getPaginationRowModel: getPaginationRowModel(),
                    state: {
                        columnPinning: {
                            left: [],
                            right: []
                        },
                        columnSizing: {},
                        columnVisibility: {},
                        columnOrder: [],
                        pagination: {
                            pageSize,
                            pageIndex: currentPage - 1
                        },
                        sorting: [{
                            id: sortBy,
                            desc: sortOrder === 'desc'
                        }]
                    },
                    onStateChange: () => {},
                    renderFallbackValue: null
                });

                tableStore.set(newTable);

                // Update tracking variables
                lastDataLength = data.length;
                lastColumnsLength = columns.length;
                lastSortBy = sortBy;
                lastSortOrder = sortOrder;
                lastPageSize = pageSize;
                lastPageIndex = currentPage - 1;
            } catch (error) {
                console.error('Error creating table:', error);
                tableStore.set(null);
            }
        } else if (data.length === 0 || columns.length === 0) {
            tableStore.set(null);
        }
    }
</script>

<div class="tanstack-table-wrapper">
    {#if $table}
        <div class="table-container">
            <table class="modern-table">
                <thead>
                    <tr>
                        {#each $headerGroups[0]?.headers ?? [] as header}
                            <th class="table-header">
                                <button
                                    class="header-button"
                                    on:click={() => onSort(header.id)}
                                >
                                    <span class="header-text">{header.column.columnDef.header}</span>
                                    {#if sortBy === header.id}
                                        <span class="sort-indicator">{sortOrder === 'asc' ? '↑' : '↓'}</span>
                                    {/if}
                                </button>
                            </th>
                        {/each}
                    </tr>
                </thead>
                <tbody>
                    {#each $rows as row}
                        {@const isSelected = selectedRow && JSON.stringify(row.original) === JSON.stringify(selectedRow)}
                        <tr
                            class="table-row {isSelected ? 'selected' : ''}"
                            on:click={(event) => {
                                const target = event.target as HTMLElement;
                                if (target.tagName === 'INPUT' && (target as HTMLInputElement).type === 'checkbox') {
                                    return;
                                }
                                const cell = target.closest('td');
                                if (cell && cell.cellIndex === 0) {
                                    return;
                                }
                                onRowClick(row.original);
                            }}
                        >
                            {#each row.getVisibleCells() as cell}
                                <td class="table-cell" class:no-wrap={cell.column.id !== 'sourceImage' && cell.column.id !== 'targetImage'}>
                                    {#if typeof cell.column.columnDef.cell === 'function'}
                                        {@html cell.column.columnDef.cell(cell.getContext())}
                                    {:else}
                                        {cell.getValue()}
                                    {/if}
                                </td>
                            {/each}
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>

        <div class="table-footer">
            {#if Math.ceil(data.length / pageSize) > 1}
                <div class="pagination-controls">
                    <button
                        class="pagination-button"
                        disabled={currentPage <= 1}
                        on:click={() => onPageChange(currentPage - 1)}
                    >
                        Previous
                    </button>
                    <button
                        class="pagination-button"
                        disabled={currentPage >= Math.ceil(data.length / pageSize)}
                        on:click={() => onPageChange(currentPage + 1)}
                    >
                        Next
                    </button>
                </div>
            {/if}
            <div class="results-info">
                {#if Math.ceil(data.length / pageSize) > 1}
                    Showing <span class="info-emphasis">{currentPage}</span> to <span class="info-emphasis">{Math.ceil(data.length / pageSize)}</span> of{' '}
                {/if}
                <span class="info-emphasis">{data.length}</span> results
            </div>
        </div>
    {:else}
        <div class="empty-state">
            <svg class="empty-icon" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <h3 class="empty-title">No data available</h3>
            <p class="empty-text">There is no data to display at this time.</p>
        </div>
    {/if}
</div>

<style>
    /* Modern table wrapper */
    .tanstack-table-wrapper {
        width: 100%;
    }

    .table-container {
        overflow-x: auto;
        border: 1px solid #e5e7eb;
        border-radius: 0.5rem;
        box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
        max-width: fit-content;
    }

    :global(.dark-theme) .table-container {
        border-color: #404040;
    }

    /* Table styling */
    .modern-table {
        width: auto;
        border-collapse: collapse;
        table-layout: auto;
        background: white;
    }

    :global(.dark-theme) .modern-table {
        background: #1a1a1a;
    }

    /* Header styling */
    .modern-table thead {
        background: linear-gradient(180deg, #f9fafb 0%, #f3f4f6 100%);
        border-bottom: 2px solid #e5e7eb;
    }

    :global(.dark-theme) .modern-table thead {
        background: linear-gradient(180deg, #2d2d2d 0%, #252525 100%);
        border-bottom-color: #404040;
    }

    .table-header {
        padding: 0.75rem 1rem;
        text-align: left;
        font-size: 0.75rem;
        font-weight: 600;
        text-transform: uppercase;
        letter-spacing: 0.05em;
        color: #6b7280;
        border-right: 1px solid #e5e7eb;
    }

    :global(.dark-theme) .table-header {
        color: #9ca3af;
        border-right-color: #404040;
    }

    .table-header:last-child {
        border-right: none;
    }

    .table-header:first-child {
        width: 100px;
        text-align: center;
        padding: 0.5rem 0;
    }

    .table-header:nth-child(2) {
        width: 100px;
        text-align: center;
        padding: 0.5rem 0.25rem;
    }

    .header-button {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        width: 100%;
        background: none;
        border: none;
        cursor: pointer;
        color: inherit;
        font: inherit;
        padding: 0;
        transition: color 0.15s;
    }

    .header-button:hover {
        color: #374151;
    }

    :global(.dark-theme) .header-button:hover {
        color: #d1d5db;
    }

    .header-text {
        flex: 1;
        text-align: left;
    }

    .sort-indicator {
        font-size: 0.875rem;
        opacity: 0.7;
    }

    /* Row styling */
    .table-row {
        border-bottom: 1px solid #f3f4f6;
        transition: background-color 0.15s;
        cursor: pointer;
    }

    :global(.dark-theme) .table-row {
        border-bottom-color: #2d2d2d;
    }

    .table-row:hover {
        background-color: #f9fafb;
    }

    :global(.dark-theme) .table-row:hover {
        background-color: #252525;
    }

    .table-row.selected {
        background-color: #eff6ff;
        border-left: 3px solid #3b82f6;
    }

    :global(.dark-theme) .table-row.selected {
        background-color: rgba(59, 130, 246, 0.2);
        border-left-color: #60a5fa;
    }

    .table-row.selected:hover {
        background-color: #dbeafe;
    }

    :global(.dark-theme) .table-row.selected:hover {
        background-color: rgba(59, 130, 246, 0.3);
    }

    .table-row:last-child {
        border-bottom: none;
    }

    /* Cell styling */
    .table-cell {
        padding: 0.75rem 1rem;
        font-size: 0.875rem;
        color: #111827;
        border-right: 1px solid #f3f4f6;
    }

    :global(.dark-theme) .table-cell {
        color: #e5e7eb;
        border-right-color: #2d2d2d;
    }

    .table-cell:last-child {
        border-right: none;
    }

    .table-cell.no-wrap {
        white-space: nowrap;
    }

    /* Image cells */
    .table-cell:first-child {
        text-align: center;
        vertical-align: middle;
        padding: 0;
    }

    .table-cell:nth-child(2) {
        text-align: center;
        vertical-align: middle;
        padding: 0.25rem;
    }

    .table-cell :global(img) {
        display: block;
        margin: 0 auto;
    }

    /* Footer styling */
    .table-footer {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 0.75rem 1rem;
        background: #f9fafb;
        border-top: 1px solid #e5e7eb;
    }

    :global(.dark-theme) .table-footer {
        background: #1f1f1f;
        border-top-color: #404040;
    }

    .pagination-controls {
        display: flex;
        gap: 0.5rem;
    }

    .pagination-button {
        padding: 0.5rem 1rem;
        font-size: 0.875rem;
        font-weight: 500;
        color: #374151;
        background: white;
        border: 1px solid #d1d5db;
        border-radius: 0.375rem;
        cursor: pointer;
        transition: all 0.15s;
    }

    :global(.dark-theme) .pagination-button {
        color: #d1d5db;
        background: #2d2d2d;
        border-color: #404040;
    }

    .pagination-button:hover:not(:disabled) {
        background: #f3f4f6;
        border-color: #9ca3af;
    }

    :global(.dark-theme) .pagination-button:hover:not(:disabled) {
        background: #404040;
        border-color: #6b7280;
    }

    .pagination-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .results-info {
        font-size: 0.875rem;
        color: #6b7280;
    }

    :global(.dark-theme) .results-info {
        color: #9ca3af;
    }

    .info-emphasis {
        font-weight: 600;
        color: #111827;
    }

    :global(.dark-theme) .info-emphasis {
        color: #e5e7eb;
    }

    /* Empty state */
    .empty-state {
        padding: 3rem 2rem;
        text-align: center;
        background: white;
        border: 1px solid #e5e7eb;
        border-radius: 0.5rem;
    }

    :global(.dark-theme) .empty-state {
        background: #1a1a1a;
        border-color: #404040;
    }

    .empty-icon {
        width: 3rem;
        height: 3rem;
        margin: 0 auto;
        color: #9ca3af;
    }

    :global(.dark-theme) .empty-icon {
        color: #6b7280;
    }

    .empty-title {
        margin-top: 0.5rem;
        font-size: 0.875rem;
        font-weight: 600;
        color: #111827;
    }

    :global(.dark-theme) .empty-title {
        color: #e5e7eb;
    }

    .empty-text {
        margin-top: 0.25rem;
        font-size: 0.875rem;
        color: #6b7280;
    }

    :global(.dark-theme) .empty-text {
        color: #9ca3af;
    }
</style>