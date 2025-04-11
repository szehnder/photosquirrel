<script lang="ts">
    import { createTable, getCoreRowModel, getSortedRowModel, getPaginationRowModel } from '@tanstack/table-core';
    import type { ColumnDef, Table, RowModel, CellContext } from '@tanstack/table-core';
    import { models } from '../../wailsjs/go/models';
    import { writable, derived } from 'svelte/store';

    export let data: models.ImageFile[] = [];
    export let columns: ColumnDef<models.ImageFile>[] = [];
    export let pageSize = 20;
    export let currentPage = 1;
    export let sortBy = 'filename';
    export let sortOrder: 'asc' | 'desc' = 'asc';

    export let onPageChange: (page: number) => void;
    export let onSort: (field: string) => void;

    // Debug logging for initial props
    $: console.log('Initial Data:', data);
    $: console.log('Initial Columns:', columns);

    // Create stores for data and columns
    let dataStore = writable<models.ImageFile[]>(data);
    let columnsStore = writable<ColumnDef<models.ImageFile>[]>(columns);

    // Update stores when props change
    $: {
        console.log('Updating stores with new data:', data);
        dataStore.set(data);
        columnsStore.set(columns);
    }

    // Create a store for the table instance
    let tableStore = writable<Table<models.ImageFile> | null>(null);

    // Initialize the table
    $: {
        if (data.length === 0 || columns.length === 0) {
            console.log('Skipping table creation - no data or columns');
            tableStore.set(null);
        } else {
            console.log('Creating table with data:', $dataStore);
            console.log('Creating table with columns:', $columnsStore);
            
            try {
                let table = createTable({
                    data: $dataStore,
                    columns: $columnsStore,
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

                console.log('Created table instance:', table);
                tableStore.set(table);
            } catch (error) {
                console.error('Error creating table:', error);
                tableStore.set(null);
            }
        }
    }

    // Get the current table instance and its properties using derived stores
    const table = derived(tableStore, ($tableStore) => $tableStore);
    const rows = derived(table, ($table) => $table?.getRowModel()?.rows ?? []);
    const headerGroups = derived(table, ($table) => $table?.getHeaderGroups() ?? []);

    // Debug logging for derived values
    $: {
        console.log('Current table:', $table);
        if ($table) {
            console.log('Row model:', $table.getRowModel());
            console.log('Rows:', $rows);
            console.log('Row count:', $rows.length);
            console.log('Header groups:', $headerGroups);
            console.log('Header group count:', $headerGroups.length);
            if ($headerGroups.length > 0) {
                console.log('First header group:', $headerGroups[0]);
                console.log('Headers:', $headerGroups[0]?.headers);
            }
        }
    }
</script>

<div class="space-y-4">
    {#if $table}
        <div class="overflow-x-auto rounded-lg border border-gray-200 shadow-sm">
            <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                    <tr>
                        {#each $headerGroups[0]?.headers ?? [] as header}
                            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                                <button
                                    class="flex items-center gap-1 hover:text-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
                                    on:click={() => onSort(header.id)}
                                >
                                    {header.column.columnDef.header}
                                    {sortBy === header.id ? (sortOrder === 'asc' ? '↑' : '↓') : ''}
                                </button>
                            </th>
                        {/each}
                    </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                    {#each $rows as row}
                        <tr class="hover:bg-gray-50 transition-colors duration-150">
                            {#each row.getVisibleCells() as cell}
                                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                                    {#if typeof cell.column.columnDef.cell === 'function'}
                                        {cell.column.columnDef.cell(cell.getContext())}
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

        <div class="flex items-center justify-between border-t border-gray-200 bg-white px-4 py-3 sm:px-6">
            <div class="flex flex-1 justify-between sm:hidden">
                <button 
                    class="relative inline-flex items-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                    disabled={currentPage === 1}
                    on:click={() => onPageChange(currentPage - 1)}
                >
                    Previous
                </button>
                <button 
                    class="relative ml-3 inline-flex items-center rounded-md border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
                    disabled={currentPage >= Math.ceil(data.length / pageSize)}
                    on:click={() => onPageChange(currentPage + 1)}
                >
                    Next
                </button>
            </div>
            <div class="hidden sm:flex sm:flex-1 sm:items-center sm:justify-between">
                <div>
                    <p class="text-sm text-gray-700">
                        Showing <span class="font-medium">{currentPage}</span> to <span class="font-medium">{Math.ceil(data.length / pageSize)}</span> of{' '}
                        <span class="font-medium">{data.length}</span> results
                    </p>
                </div>
            </div>
        </div>
    {:else}
        <div class="text-center p-8 bg-white rounded-lg border border-gray-200 shadow-sm">
            <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <h3 class="mt-2 text-sm font-semibold text-gray-900">No data available</h3>
            <p class="mt-1 text-sm text-gray-500">There is no data to display at this time.</p>
        </div>
    {/if}
</div> 

<style>
    table {
  width: 100%;
  border-collapse: collapse;
  margin: 1rem 0; /* Add some space around the table */
  font-family: sans-serif; /* Choose a readable font */
}

th, td {
  border: 1px solid #ddd; /* Light gray border */
  padding: 0.75rem; /* Add padding for better readability */
  text-align: left; /* Align text to the left */
}

th {
  background-color: #f4f4f4; /* Light gray header background */
  font-weight: bold; /* Make header text bold */
  text-transform: uppercase; /* Uppercase header text */
}

td:hover {
  background-color: #eee; /* Highlight on hover */
}
</style>