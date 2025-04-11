<script lang="ts">
    import type { models } from '../../wailsjs/go/models';
    import TanStackTable from './TanStackTable.svelte';
    import type { ColumnDef } from '@tanstack/table-core';

    export let matches: models.PotentialMatchDetails[] = [];
    export let onMatchClick: (match: models.PotentialMatchDetails) => void;

    interface ImageCell {
        type: 'image';
        props: {
            base64: string | null;
            alt: string;
        };
    }

    const columns: ColumnDef<models.PotentialMatchDetails>[] = [
        {
            accessorKey: 'target_base64',
            header: 'Preview',
            cell: ({ row }) => {
                const match = row.original;
                if (match.target_base64) {
                    return `<div class="w-24 h-24 overflow-hidden rounded"><img src="data:image/jpeg;base64,${match.target_base64}" alt="${match.target_filename}" class="w-full h-full object-cover" /></div>`;
                } else {
                    return `<div class="w-24 h-24 bg-surface-300 flex items-center justify-center rounded">No preview</div>`;
                }
            }
        },
        {
            accessorKey: 'target_filename',
            header: 'Filename',
            cell: ({ row }) => row.original.target_filename
        },
        {
            accessorKey: 'target_filepath',
            header: 'Path',
            cell: ({ row }) => row.original.target_filepath
        },
        {
            accessorKey: 'target_filesize',
            header: 'Size',
            cell: ({ row }) => {
                const sizeInMB = (row.original.target_filesize / (1024 * 1024)).toFixed(2);
                return `${sizeInMB} MB`;
            }
        }
    ];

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
        sortBy="target_filename"
        sortOrder="asc"
        onPageChange={() => {}}
        onSort={() => {}}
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