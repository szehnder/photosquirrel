<script lang="ts">
    import { models } from '../../wailsjs/go/models';
    import TanStackTable from './TanStackTable.svelte';
    import type { ColumnDef, CellContext } from '@tanstack/table-core';
    import { createEventDispatcher, onMount } from 'svelte';

    export let images: models.ImageFile[] = [];
    export let currentPage = 1;
    export let pageSize = 20;
    export let sortBy = 'filename';
    export let sortOrder: 'asc' | 'desc' = 'asc';

    export let onPageChange: (page: number) => void;
    export let onSort: (field: string) => void;
    export let onImageClick: (image: models.ImageFile) => void = () => {};
    export let onClassifySelected: (imageIds: number[]) => void = () => {};
    export let onReclassifyImage: (imageId: number) => void = () => {};

    let showOnlyUnclassified = false;
    let selectedImages: Set<number> = new Set();

    // Reactive values
    $: selectedIds = Array.from(selectedImages);
    $: selectedCount = selectedIds.length;

    // Filter images based on classification status
    $: filteredImages = showOnlyUnclassified
        ? images.filter(img => !img.classification || img.classification.trim() === '')
        : images;

    // Table data without modification - let the button handle its own state
    $: tableData = filteredImages;

    // Update the count displays
    $: classifiedCount = images.filter(img => img.classification && img.classification.trim() !== '').length;
    $: unclassifiedCount = images.length - classifiedCount;

    // Clean up selections when filtering changes
    $: {
        if (showOnlyUnclassified || !showOnlyUnclassified) {
            const visibleImageIds = new Set(tableData.map(img => img.ID));
            selectedImages = new Set([...selectedImages].filter(id => visibleImageIds.has(id)));
        }
    }

    // Create stable columns with toggle button
    const columns: ColumnDef<models.ImageFile>[] = [
        {
            id: 'select',
            header: 'Select',
            cell: (info: CellContext<models.ImageFile, unknown>) => {
                const image = info.row.original;
                const isSelected = selectedImages.has(image.ID);
                return `
                    <div class="flex items-center justify-center">
                        <button
                            class="toggle-button ${isSelected ? 'selected' : 'unselected'}"
                            data-image-id="${image.ID}"
                            aria-label="${isSelected ? 'Deselect' : 'Select'} image ${image.filename}"
                        >
                            ${isSelected ? '✓' : '○'}
                        </button>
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
            cell: (info: CellContext<models.ImageFile, unknown>) => {
                const classification = info.getValue() as string;
                const hasClassification = classification && classification.trim() !== '';
                if (hasClassification) {
                    return `
                        <div class="flex items-center gap-2">
                            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-300">
                                ✓ ${formatClassification(classification)}
                            </span>
                            <button class="text-xs text-blue-600 hover:text-blue-800 dark:text-blue-400 dark:hover:text-blue-300 reclassify-btn" data-image-id="${info.row.original.ID}">
                                Reclassify
                            </button>
                        </div>
                    `;
                } else {
                    return `
                        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-400">
                            Not classified
                        </span>
                    `;
                }
            },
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
        if (selectedCount === tableData.length && tableData.length > 0) {
            // Deselect all visible images
            tableData.forEach(img => selectedImages.delete(img.ID));
        } else {
            // Select all visible images
            tableData.forEach(img => selectedImages.add(img.ID));
        }
        selectedImages = selectedImages; // Trigger reactivity
    }

    function toggleSelection(imageId: number) {
        if (selectedImages.has(imageId)) {
            selectedImages.delete(imageId);
        } else {
            selectedImages.add(imageId);
        }
        selectedImages = selectedImages; // Trigger reactivity
    }


    async function handleClassifySelected() {
        if (selectedCount === 0) return;

        // Show confirmation for large batches
        if (selectedCount > 50) {
            const confirmed = confirm(
                `You are about to classify ${selectedCount} images. This may take a while and use API credits. Are you sure you want to continue?`
            );
            if (!confirmed) return;
        }

        onClassifySelected(selectedIds);
    }

    function handleRowClick(image: models.ImageFile) {
        onImageClick(image);
    }

    // Handle toggle button clicks and other events via event delegation
    function handleTableClick(event: Event) {
        const target = event.target as HTMLElement;

        // Handle toggle button clicks
        if (target.classList.contains('toggle-button')) {
            const imageId = parseInt(target.getAttribute('data-image-id') || '0');
            if (imageId > 0) {
                toggleSelection(imageId);
                event.stopPropagation(); // Prevent row click
            }
            return;
        }

        // If clicking on a reclassify button, handle reclassification
        if (target.classList.contains('reclassify-btn')) {
            const imageId = parseInt(target.getAttribute('data-image-id') || '0');
            if (imageId > 0) {
                const confirmed = confirm(
                    'This image is already classified. Do you want to reclassify it? This may overwrite the existing classification.'
                );
                if (confirmed) {
                    onReclassifyImage(imageId);
                }
                event.stopPropagation(); // Prevent row click
            }
            return;
        }

        // If clicking on the select column (first column), prevent row click
        const cell = target.closest('td');
        if (cell && cell.cellIndex === 0) {
            event.stopPropagation(); // Prevent row click for select column
        }
    }

</script>

<div class="space-y-2">
    <div class="flex justify-between items-center">
        <div class="flex flex-col gap-1">
            <h2 class="text-xl font-semibold">Images in Scan</h2>
            <div class="text-sm text-gray-600 dark:text-gray-400">
                {classifiedCount} classified • {unclassifiedCount} unclassified • {images.length} total
                {#if showOnlyUnclassified}
                    (showing {tableData.length} unclassified)
                {/if}
            </div>
        </div>
        <div class="flex items-center gap-4">
            <label class="flex items-center gap-2 text-sm">
                <input
                    type="checkbox"
                    bind:checked={showOnlyUnclassified}
                    class="checkbox"
                />
                Show only unclassified
            </label>
            <button
                class="btn btn-sm variant-outline-secondary"
                on:click={handleSelectAll}
            >
                {selectedCount === tableData.length && tableData.length > 0 ? 'Deselect All' : 'Select All'}
            </button>
            {#if selectedCount > 0}
                <span class="text-sm text-gray-600 dark:text-gray-400">
                    {selectedCount} of {tableData.length} selected
                </span>
                <button
                    class="btn btn-sm variant-filled-primary"
                    on:click={handleClassifySelected}
                >
                    Classify {selectedCount} Image{selectedCount === 1 ? '' : 's'}
                </button>
            {:else}
                <span class="text-sm text-gray-500 italic">
                    Select images to classify them
                </span>
            {/if}
        </div>
    </div>

    {#key selectedIds.join(',')}
        <TanStackTable
            data={tableData}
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
    {/key}
</div>

<style>
    :global(.checkbox) {
        width: 16px;
        height: 16px;
        cursor: pointer;
    }

    :global(.toggle-button) {
        width: 32px;
        height: 32px;
        border-radius: 50%;
        border: 2px solid #d1d5db;
        background: white;
        cursor: pointer;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 16px;
        font-weight: bold;
        transition: all 0.2s ease;
        user-select: none;
    }

    :global(.toggle-button:hover) {
        border-color: #3b82f6;
        transform: scale(1.1);
    }

    :global(.toggle-button.unselected) {
        color: #9ca3af;
        border-color: #d1d5db;
        background: white;
    }

    :global(.toggle-button.selected) {
        color: white;
        background: #3b82f6;
        border-color: #3b82f6;
    }

    :global(.dark .toggle-button.unselected) {
        background: #374151;
        border-color: #6b7280;
        color: #9ca3af;
    }

    :global(.dark .toggle-button.selected) {
        background: #3b82f6;
        border-color: #3b82f6;
        color: white;
    }
</style>