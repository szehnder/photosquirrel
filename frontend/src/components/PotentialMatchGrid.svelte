<script lang="ts">
    import { createColumnHelper } from '@tanstack/table-core';
    import { openMatchComparison } from '../lib/modalStore';
    import type { PotentialMatch } from '../types';
    import TanStackTable from './TanStackTable.svelte';
    import type { ColumnDef } from '@tanstack/table-core';

    export let matches: PotentialMatch[] = [];
    export let onMatchClick: (match: PotentialMatch) => void;

    const columnHelper = createColumnHelper<PotentialMatch>();

    const columns = [
        {
            id: 'sourceImage',
            header: 'Source Image',
            accessorKey: 'sourceImage',
            cell: info => `<img src="data:image/jpeg;base64,${info.getValue()}" alt="Source Image" class="w-8 h-8 object-cover rounded" />`
        },
        {
            id: 'targetImage',
            header: 'Target Image',
            accessorKey: 'targetImage',
            cell: info => `<img src="data:image/jpeg;base64,${info.getValue()}" alt="Target Image" class="w-8 h-8 object-cover rounded" />`
        },
        {
            id: 'similarity',
            header: 'Similarity',
            accessorKey: 'similarity',
            cell: info => `${info.getValue()}%`
        },
        {
            id: 'decision',
            header: 'Decision',
            accessorKey: 'decision',
            cell: info => {
                const decision = info.getValue() as string | undefined;
                if (!decision) return '-';
                
                const decisionMap = {
                    'keep-original': 'Keep Original',
                    'keep-match': 'Keep Match',
                    'keep-both': 'Keep Both'
                };
                
                return (
                    `<span class="badge variant-filled-${decision === 'keep-both' ? 'tertiary' : 'success'}">
                        ${decisionMap[decision as keyof typeof decisionMap]}
                    </span>`
                );
            }
        }
    ] as ColumnDef<PotentialMatch>[];

    function handleRowClick(row: PotentialMatch) {
        onMatchClick(row);
    }
</script>

<div class="mt-8">
    <TanStackTable
        data={matches}
        columns={columns}
        pageSize={20}
        currentPage={1}
        sortBy="target_filename"
        sortOrder="asc"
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