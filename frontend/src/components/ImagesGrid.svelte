<script lang="ts">
    import { models } from '../../wailsjs/go/models';
    import TanStackTable from './TanStackTable.svelte';
    import type { ColumnDef, CellContext } from '@tanstack/table-core';

    export let images: models.ImageFile[] = [];
    export let currentPage = 1;
    export let pageSize = 20;
    export let sortBy = 'filename';
    export let sortOrder: 'asc' | 'desc' = 'asc';

    export let onPageChange: (page: number) => void;
    export let onSort: (field: string) => void;

    function formatDate(dateStr: string): string {
        try {
            const date = new Date(dateStr);
            if (isNaN(date.getTime())) {
                return 'Invalid date';
            }
            return `${date.toLocaleDateString()} at ${date.toLocaleTimeString()}`;
        } catch (e) {
            return 'Invalid date';
        }
    }

    function formatFileSize(bytes: number): string {
        if (bytes < 1024) return bytes + ' B';
        if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
        if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
        return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
    }

    const columns: ColumnDef<models.ImageFile>[] = [
        {
            accessorKey: 'filename',
            header: 'Filename',
            cell: (info: CellContext<models.ImageFile, string>) => info.getValue(),
        },
        {
            accessorKey: 'file_path',
            header: 'Path',
            cell: (info: CellContext<models.ImageFile, string>) => info.getValue(),
        },
        {
            accessorKey: 'file_size',
            header: 'Size',
            cell: (info: CellContext<models.ImageFile, number>) => formatFileSize(info.getValue()),
        },
        {
            accessorKey: 'extension',
            header: 'Extension',
            cell: (info: CellContext<models.ImageFile, string>) => info.getValue(),
        },
        {
            accessorKey: 'modified_at',
            header: 'Date Modified',
            cell: (info: CellContext<models.ImageFile, string>) => formatDate(info.getValue()),
        },
    ];
</script>

<div class="space-y-4">
    <h2 class="text-xl font-semibold">Images in Scan</h2>

    <TanStackTable
        data={images}
        {columns}
        {pageSize}
        {currentPage}
        {sortBy}
        {sortOrder}
        {onPageChange}
        {onSort}
    />
</div> 