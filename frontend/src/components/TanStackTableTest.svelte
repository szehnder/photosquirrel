<script lang="ts">
    import TanStackTable from './TanStackTable.svelte';
    import type { ColumnDef } from '@tanstack/table-core';
    import { models } from '../../wailsjs/go/models';

    // Sample data matching ImageFile type
    let testData: models.ImageFile[] = [
        models.ImageFile.createFrom({
            ID: 1,
            CreatedAt: new Date().toISOString(),
            UpdatedAt: new Date().toISOString(),
            DeletedAt: null,
            filename: 'test1.jpg',
            file_path: '/path/to/test1.jpg',
            file_size: 1024 * 1024, // 1MB
            extension: 'jpg',
            modified_at: new Date().toISOString(),
            scan_pass_id: 1,
            image_hash: 'abc123',
            hash_kind: 1,
            hash_error: undefined,
            decode_error: undefined,
            exif_error: undefined,
            exif_data: [],
            thumbnail: [],
            uuid: []
        }),
        models.ImageFile.createFrom({
            ID: 2,
            CreatedAt: new Date().toISOString(),
            UpdatedAt: new Date().toISOString(),
            DeletedAt: null,
            filename: 'test2.png',
            file_path: '/path/to/test2.png',
            file_size: 2 * 1024 * 1024, // 2MB
            extension: 'png',
            modified_at: new Date(Date.now() - 86400000).toISOString(), // yesterday
            scan_pass_id: 1,
            image_hash: 'def456',
            hash_kind: 1,
            hash_error: undefined,
            decode_error: undefined,
            exif_error: undefined,
            exif_data: [],
            thumbnail: [],
            uuid: []
        }),
        models.ImageFile.createFrom({
            ID: 3,
            CreatedAt: new Date().toISOString(),
            UpdatedAt: new Date().toISOString(),
            DeletedAt: null,
            filename: 'test3.gif',
            file_path: '/path/to/test3.gif',
            file_size: 512 * 1024, // 512KB
            extension: 'gif',
            modified_at: new Date(Date.now() - 172800000).toISOString(), // 2 days ago
            scan_pass_id: 1,
            image_hash: 'ghi789',
            hash_kind: 1,
            hash_error: undefined,
            decode_error: undefined,
            exif_error: undefined,
            exif_data: [],
            thumbnail: [],
            uuid: []
        })
    ];

    // Debug logging
    $: console.log('Test data:', testData);

    // Column definitions
    const columns: ColumnDef<models.ImageFile>[] = [
        {
            accessorKey: 'filename',
            header: 'Filename'
        },
        {
            accessorKey: 'file_path',
            header: 'Path'
        },
        {
            accessorKey: 'file_size',
            header: 'Size',
            cell: (info) => {
                const bytes = info.getValue() as number;
                if (bytes < 1024) return bytes + ' B';
                if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
                if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
                return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
            }
        },
        {
            accessorKey: 'extension',
            header: 'Extension'
        },
        {
            accessorKey: 'modified_at',
            header: 'Date Modified',
            cell: (info) => {
                const dateStr = info.getValue() as string;
                const date = new Date(dateStr);
                return date.toLocaleDateString() + ' ' + date.toLocaleTimeString();
            }
        }
    ];

    // Debug logging
    $: console.log('Columns:', columns);

    let currentPage = 1;
    let pageSize = 2;
    let sortBy = 'filename';
    let sortOrder: 'asc' | 'desc' = 'asc';

    function handlePageChange(page: number) {
        currentPage = page;
        console.log('Page changed to:', page);
    }

    function handleSort(field: string) {
        console.log('Sorting by:', field);
        if (sortBy === field) {
            sortOrder = sortOrder === 'asc' ? 'desc' : 'asc';
        } else {
            sortBy = field;
            sortOrder = 'asc';
        }
    }
</script>

<div class="p-4">
    <h2 class="text-xl font-semibold mb-4">TanStackTable Test</h2>
    <TanStackTable
        data={testData}
        {columns}
        {pageSize}
        {currentPage}
        {sortBy}
        {sortOrder}
        onPageChange={handlePageChange}
        onSort={handleSort}
    />
</div> 