<script lang="ts">
    import { createColumnHelper } from '@tanstack/table-core';
    import { openMatchComparison } from '../lib/modalStore';
    import { models } from '../../wailsjs/go/models';
    import TanStackTable from './TanStackTable.svelte';
    import type { ColumnDef } from '@tanstack/table-core';

    export let matches: models.PotentialMatchDetails[] = [];
    export let onMatchClick: (match: models.PotentialMatchDetails) => void;

    const columnHelper = createColumnHelper<models.PotentialMatchDetails>();

    const columns = [
        {
            id: 'sourceImage',
            header: 'Source Image',
            accessorKey: 'target_base64',
            cell: info => {
                const match = info.row.original;
                const isSelected = match.selected_image_id === match.target_id;
                const isMoved = match.moved_image_id === match.target_id;
                
                return `
                    <div class="relative">
                        <img src="data:image/jpeg;base64,${info.getValue()}" alt="Source Image" class="w-8 h-8 object-cover rounded" />
                        ${isSelected ? '<div class="absolute -top-1 -right-1 bg-green-500 text-white rounded-full p-0.5"><svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"></path></svg></div>' : ''}
                        ${isMoved ? '<div class="absolute -top-1 -left-1 bg-orange-500 text-white rounded-full p-0.5"><svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M3 17a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zM6.293 6.707a1 1 0 010-1.414l3-3a1 1 0 011.414 0l3 3a1 1 0 01-1.414 1.414L11 5.414V13a1 1 0 11-2 0V5.414L7.707 6.707a1 1 0 01-1.414 0z" clip-rule="evenodd"></path></svg></div>' : ''}
                    </div>
                `;
            }
        },
        {
            id: 'targetImage',
            header: 'Target Image',
            accessorKey: 'match_base64',
            cell: info => {
                const match = info.row.original;
                const isSelected = match.selected_image_id === match.match_id;
                const isMoved = match.moved_image_id === match.match_id;
                
                return `
                    <div class="relative">
                        <img src="data:image/jpeg;base64,${info.getValue()}" alt="Target Image" class="w-8 h-8 object-cover rounded" />
                        ${isSelected ? '<div class="absolute -top-1 -right-1 bg-green-500 text-white rounded-full p-0.5"><svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd"></path></svg></div>' : ''}
                        ${isMoved ? '<div class="absolute -top-1 -left-1 bg-orange-500 text-white rounded-full p-0.5"><svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M3 17a1 1 0 011-1h12a1 1 0 110 2H4a1 1 0 01-1-1zM6.293 6.707a1 1 0 010-1.414l3-3a1 1 0 011.414 0l3 3a1 1 0 01-1.414 1.414L11 5.414V13a1 1 0 11-2 0V5.414L7.707 6.707a1 1 0 01-1.414 0z" clip-rule="evenodd"></path></svg></div>' : ''}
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
                const match = info.row.original;
                if (!match.decision_type) return 'Pending';
                
                switch (match.decision_type) {
                    case 'keep-original':
                        return `<span class="text-green-600 font-medium">✓ Original Kept</span>`;
                    case 'keep-match':
                        return `<span class="text-green-600 font-medium">✓ Match Kept</span>`;
                    case 'keep-both':
                        return `<span class="text-blue-600 font-medium">✓ Both Kept</span>`;
                    default:
                        return 'Pending';
                }
            }
        }
    ] as ColumnDef<models.PotentialMatchDetails>[];

    function handleRowClick(row: models.PotentialMatchDetails) {
        onMatchClick(row);
    }
</script>

<div class="mt-8">
    <TanStackTable
        data={matches}
        columns={columns}
        pageSize={20}
        currentPage={1}
        sortBy="confidence"
        sortOrder="desc"
        onPageChange={() => {}}
        onSort={() => {}}
        onRowClick={handleRowClick}
    />
</div>

<style>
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