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
    export let onImageClick: (image: models.ImageFile) => void = () => {};
    export let onClassifySelected: (imageIds: number[]) => void = () => {};

    let selectedImages: Set<number> = new Set();
    let selectAll = false;

    // Create reactive columns that update when selection changes
    $: columns = [
        {
            id: 'select',
            header: 'Select',
            cell: (info: CellContext<models.ImageFile, unknown>) => {
                const image = info.row.original;
                const isChecked = selectedImages.has(image.ID);
                return `
                    <div class="flex items-center justify-center">
                        <input 
                            type="checkbox" 
                            ${isChecked ? 'checked' : ''} 
                            class="checkbox"
                            data-image-id="${image.ID}"
                        />
                    </div>
                `;
            }
        },
        {
            accessorKey: 'filename',
            header: 'Filename',
            cell: (info: CellContext<models.ImageFile, unknown>) => info.getValue() as string,
        },
        {
            accessorKey: 'file_path',
            header: 'Path',
            cell: (info: CellContext<models.ImageFile, unknown>) => info.getValue() as string,
        },
        {
            accessorKey: 'file_size',
            header: 'Size',
            cell: (info: CellContext<models.ImageFile, unknown>) => formatFileSize(info.getValue() as number),
        },
        {
            accessorKey: 'extension',
            header: 'Extension',
            cell: (info: CellContext<models.ImageFile, unknown>) => info.getValue() as string,
        },
        {
            accessorKey: 'classification',
            header: 'Classification',
            cell: (info: CellContext<models.ImageFile, unknown>) => formatClassification(info.getValue() as string),
        },
        {
            accessorKey: 'modified_at',
            header: 'Date Modified',
            cell: (info: CellContext<models.ImageFile, unknown>) => formatDate(info.getValue() as string),
        },
    ];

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

    function formatClassification(classification: string | null | undefined): string {
        if (!classification) return 'Not classified';
        return classification.split(',').map(cat => cat.trim()).join(', ');
    }

    function handleSelectAll() {
        if (selectAll) {
            selectedImages.clear();
        } else {
            images.forEach(img => selectedImages.add(img.ID));
        }
        selectAll = !selectAll;
        selectedImages = selectedImages; // Trigger reactivity
    }

    function handleSelectImage(imageId: number, checked: boolean) {
        if (checked) {
            selectedImages.add(imageId);
        } else {
            selectedImages.delete(imageId);
        }
        selectedImages = selectedImages; // Trigger reactivity
        selectAll = selectedImages.size === images.length;
    }

    function handleClassifySelected() {
        const selectedIds = Array.from(selectedImages);
        if (selectedIds.length > 0) {
            onClassifySelected(selectedIds);
        }
    }

    function handleRowClick(image: models.ImageFile) {
        onImageClick(image);
    }

    // Handle checkbox events via event delegation
    function handleTableClick(event: Event) {
        const target = event.target as HTMLElement;
        
        // If clicking on a checkbox, handle the selection
        if (target.tagName === 'INPUT' && (target as HTMLInputElement).type === 'checkbox') {
            const checkbox = target as HTMLInputElement;
            const imageId = parseInt(checkbox.getAttribute('data-image-id') || '0');
            if (imageId > 0) {
                handleSelectImage(imageId, checkbox.checked);
                event.stopPropagation(); // Prevent row click
            }
        }
        
        // If clicking on the checkbox column (first column), prevent row click
        const cell = target.closest('td');
        if (cell && cell.cellIndex === 0) {
            event.stopPropagation(); // Prevent row click for checkbox column
        }
    }
</script>

<div class="space-y-4">
    <div class="flex justify-between items-center">
        <h2 class="text-xl font-semibold">Images in Scan</h2>
        <div class="flex items-center gap-4">
            <label class="flex items-center gap-2 cursor-pointer">
                <input 
                    type="checkbox" 
                    checked={selectAll}
                    on:change={handleSelectAll}
                    class="checkbox"
                />
                <span class="text-sm">Select All</span>
            </label>
            {#if selectedImages.size > 0}
                <button 
                    class="btn btn-sm variant-filled-primary"
                    on:click={handleClassifySelected}
                >
                    Classify Selected ({selectedImages.size})
                </button>
            {/if}
        </div>
    </div>

    <TanStackTable
        data={images}
        columns={columns}
        pageSize={pageSize}
        currentPage={currentPage}
        sortBy={sortBy}
        sortOrder={sortOrder}
        onPageChange={onPageChange}
        onSort={onSort}
        onRowClick={handleRowClick}
        on:click={handleTableClick}
    />
</div>

<style>
    :global(.checkbox) {
        width: 16px;
        height: 16px;
        cursor: pointer;
    }
</style> 