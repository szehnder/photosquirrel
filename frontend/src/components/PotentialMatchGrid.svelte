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
            cell: info => `<img src="data:image/jpeg;base64,${info.getValue()}" alt="Source Image" class="w-8 h-8 object-cover rounded" />`
        },
        {
            id: 'targetImage',
            header: 'Target Image',
            accessorKey: 'match_base64',
            cell: info => `<img src="data:image/jpeg;base64,${info.getValue()}" alt="Target Image" class="w-8 h-8 object-cover rounded" />`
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