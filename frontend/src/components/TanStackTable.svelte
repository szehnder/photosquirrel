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

<div>
    {#if $table}
        <div class="overflow-x-auto border border-gray-200 dark:border-gray-700 shadow-sm">
            <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
                <thead class="bg-gray-50 dark:bg-gray-800">
                    <tr>
                        {#each $headerGroups[0]?.headers ?? [] as header}
                            <th scope="col" class="px-3 py-2 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                                <button
                                    class="flex items-center gap-1 w-full text-left hover:text-gray-700 dark:hover:text-gray-300 focus:outline-none"
                                    on:click={() => onSort(header.id)}
                                >
                                    <span class="truncate">{header.column.columnDef.header}</span>
                                    {#if sortBy === header.id}
                                        <span class="text-gray-400 dark:text-gray-500">{sortOrder === 'asc' ? '↑' : '↓'}</span>
                                    {/if}
                                </button>
                            </th>
                        {/each}
                    </tr>
                </thead>
                <tbody class="bg-white dark:bg-gray-900 divide-y divide-gray-200 dark:divide-gray-700">
                    {#each $rows as row}
                        <tr
                            class="hover:bg-gray-50 dark:hover:bg-gray-800 transition-colors duration-150 cursor-pointer"
                            on:click={(event) => {
                                // Check if the click was on a checkbox or in the checkbox column
                                const target = event.target as HTMLElement;
                                if (target.tagName === 'INPUT' && (target as HTMLInputElement).type === 'checkbox') {
                                    return; // Don't trigger row click for checkbox
                                }
                                const cell = target.closest('td');
                                if (cell && cell.cellIndex === 0) {
                                    return; // Don't trigger row click for first column (checkbox column)
                                }
                                onRowClick(row.original);
                            }}
                        >
                            {#each row.getVisibleCells() as cell}
                                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-gray-100">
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

        <div class="flex items-center justify-between border-t border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-900 px-4 py-3">
            {#if Math.ceil(data.length / pageSize) > 1}
                <div class="flex items-center gap-4">
                    <button
                        class="relative inline-flex items-center rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed"
                        disabled={currentPage <= 1}
                        on:click={() => onPageChange(currentPage - 1)}
                    >
                        Previous
                    </button>
                    <button
                        class="relative inline-flex items-center rounded-md border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800 px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed"
                        disabled={currentPage >= Math.ceil(data.length / pageSize)}
                        on:click={() => onPageChange(currentPage + 1)}
                    >
                        Next
                    </button>
                </div>
            {/if}
            <div>
                <p class="text-sm text-gray-700 dark:text-gray-300">
                    {#if Math.ceil(data.length / pageSize) > 1}
                        Showing <span class="font-medium">{currentPage}</span> to <span class="font-medium">{Math.ceil(data.length / pageSize)}</span> of{' '}
                    {/if}
                    <span class="font-medium">{data.length}</span> results
                </p>
            </div>
        </div>
    {:else}
        <div class="text-center p-8 bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-700 shadow-sm">
            <svg class="mx-auto h-12 w-12 text-gray-400 dark:text-gray-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-gray-100">No data available</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">There is no data to display at this time.</p>
        </div>
    {/if}
</div>

<style>
    /* Remove the previous style block as we're using Tailwind classes now */
</style>