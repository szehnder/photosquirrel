<script lang="ts">
    import { onMount, onDestroy, createEventDispatcher } from 'svelte';
    import { get } from 'svelte/store';

    export let open = false;

    const dispatch = createEventDispatcher();

    let searchInput: HTMLInputElement;
    let query = '';
    let selectedIndex = 0;
    let filteredCommands: Command[] = [];

    interface Command {
        id: string;
        title: string;
        description?: string;
        icon?: string;
        category: string;
        keywords: string[];
        shortcut?: string;
        action: () => void | Promise<void>;
        disabled?: boolean;
    }

    const commands: Command[] = [
        // Scanning commands
        {
            id: 'scan-start',
            title: 'Start New Scan',
            description: 'Begin scanning a folder for images',
            icon: '🔍',
            category: 'Scanning',
            keywords: ['scan', 'start', 'new', 'folder', 'search'],
            shortcut: 'Cmd+N',
            action: () => dispatch('command', { type: 'scan-start' })
        },
        {
            id: 'scan-resume',
            title: 'Resume Last Scan',
            description: 'Continue the most recent interrupted scan',
            icon: '▶️',
            category: 'Scanning',
            keywords: ['scan', 'resume', 'continue', 'last'],
            action: () => dispatch('command', { type: 'scan-resume' })
        },
        {
            id: 'scan-stop',
            title: 'Stop Current Scan',
            description: 'Cancel the running scan operation',
            icon: '⏹️',
            category: 'Scanning',
            keywords: ['scan', 'stop', 'cancel', 'abort'],
            action: () => dispatch('command', { type: 'scan-stop' })
        },

        // View commands
        {
            id: 'view-grid',
            title: 'Grid View',
            description: 'Switch to grid layout',
            icon: '⚏',
            category: 'View',
            keywords: ['view', 'grid', 'layout', 'thumbnails'],
            shortcut: 'Cmd+1',
            action: () => dispatch('command', { type: 'view-mode', mode: 'grid' })
        },
        {
            id: 'view-list',
            title: 'List View',
            description: 'Switch to list layout',
            icon: '☰',
            category: 'View',
            keywords: ['view', 'list', 'layout', 'table'],
            shortcut: 'Cmd+2',
            action: () => dispatch('command', { type: 'view-mode', mode: 'list' })
        },
        {
            id: 'view-timeline',
            title: 'Timeline View',
            description: 'Switch to timeline layout',
            icon: '📅',
            category: 'View',
            keywords: ['view', 'timeline', 'chronological', 'date'],
            shortcut: 'Cmd+3',
            action: () => dispatch('command', { type: 'view-mode', mode: 'timeline' })
        },

        // Selection commands
        {
            id: 'select-all',
            title: 'Select All',
            description: 'Select all visible images',
            icon: '☑️',
            category: 'Selection',
            keywords: ['select', 'all', 'everything'],
            shortcut: 'Cmd+A',
            action: () => dispatch('command', { type: 'select-all' })
        },
        {
            id: 'select-none',
            title: 'Deselect All',
            description: 'Clear current selection',
            icon: '☐',
            category: 'Selection',
            keywords: ['select', 'none', 'clear', 'deselect'],
            shortcut: 'Cmd+D',
            action: () => dispatch('command', { type: 'select-none' })
        },
        {
            id: 'select-inverse',
            title: 'Invert Selection',
            description: 'Invert the current selection',
            icon: '🔄',
            category: 'Selection',
            keywords: ['select', 'invert', 'inverse', 'toggle'],
            action: () => dispatch('command', { type: 'select-inverse' })
        },

        // Duplicate commands
        {
            id: 'find-duplicates',
            title: 'Find Duplicates',
            description: 'Search for duplicate images',
            icon: '👥',
            category: 'Duplicates',
            keywords: ['duplicate', 'find', 'similar', 'match'],
            action: () => dispatch('command', { type: 'find-duplicates' })
        },
        {
            id: 'review-duplicates',
            title: 'Review Duplicates',
            description: 'Open duplicate review interface',
            icon: '🔍',
            category: 'Duplicates',
            keywords: ['duplicate', 'review', 'compare', 'decide'],
            action: () => dispatch('command', { type: 'review-duplicates' })
        },
        {
            id: 'auto-resolve-duplicates',
            title: 'Auto-Resolve Duplicates',
            description: 'Automatically resolve obvious duplicates',
            icon: '🤖',
            category: 'Duplicates',
            keywords: ['duplicate', 'auto', 'resolve', 'automatic'],
            action: () => dispatch('command', { type: 'auto-resolve-duplicates' })
        },

        // Classification commands
        {
            id: 'classify-selected',
            title: 'Classify Selected',
            description: 'Classify the selected images',
            icon: '🏷️',
            category: 'Classification',
            keywords: ['classify', 'tag', 'label', 'categorize'],
            action: () => dispatch('command', { type: 'classify-selected' })
        },
        {
            id: 'classify-all',
            title: 'Classify All Images',
            description: 'Start classification for all unclassified images',
            icon: '🏷️',
            category: 'Classification',
            keywords: ['classify', 'all', 'batch', 'tag'],
            action: () => dispatch('command', { type: 'classify-all' })
        },

        // Export commands
        {
            id: 'export-selected',
            title: 'Export Selected',
            description: 'Export selected images',
            icon: '📤',
            category: 'Export',
            keywords: ['export', 'save', 'copy', 'backup'],
            action: () => dispatch('command', { type: 'export-selected' })
        },
        {
            id: 'export-report',
            title: 'Export Report',
            description: 'Generate and export scan report',
            icon: '📊',
            category: 'Export',
            keywords: ['export', 'report', 'statistics', 'summary'],
            action: () => dispatch('command', { type: 'export-report' })
        },

        // Settings commands
        {
            id: 'open-settings',
            title: 'Open Settings',
            description: 'Open application settings',
            icon: '⚙️',
            category: 'Settings',
            keywords: ['settings', 'preferences', 'config', 'options'],
            shortcut: 'Cmd+,',
            action: () => dispatch('command', { type: 'open-settings' })
        },
        {
            id: 'toggle-theme',
            title: 'Toggle Theme',
            description: 'Switch between light and dark mode',
            icon: '🌓',
            category: 'Settings',
            keywords: ['theme', 'dark', 'light', 'mode'],
            shortcut: 'Cmd+Shift+L',
            action: () => dispatch('command', { type: 'toggle-theme' })
        },

        // Help commands
        {
            id: 'show-help',
            title: 'Show Help',
            description: 'Open help documentation',
            icon: '❓',
            category: 'Help',
            keywords: ['help', 'documentation', 'guide', 'tutorial'],
            shortcut: 'F1',
            action: () => dispatch('command', { type: 'show-help' })
        },
        {
            id: 'show-shortcuts',
            title: 'Keyboard Shortcuts',
            description: 'View all keyboard shortcuts',
            icon: '⌨️',
            category: 'Help',
            keywords: ['shortcuts', 'keyboard', 'hotkeys', 'keys'],
            shortcut: 'Cmd+/',
            action: () => dispatch('command', { type: 'show-shortcuts' })
        },
        {
            id: 'about',
            title: 'About Photo Squirrel',
            description: 'About this application',
            icon: 'ℹ️',
            category: 'Help',
            keywords: ['about', 'version', 'info', 'credits'],
            action: () => dispatch('command', { type: 'about' })
        },

        // Navigation commands
        {
            id: 'go-to-dashboard',
            title: 'Go to Dashboard',
            description: 'Navigate to main dashboard',
            icon: '🏠',
            category: 'Navigation',
            keywords: ['dashboard', 'home', 'main'],
            action: () => dispatch('command', { type: 'navigate', to: 'dashboard' })
        },
        {
            id: 'go-to-queue',
            title: 'Go to Processing Queue',
            description: 'View processing queue status',
            icon: '📋',
            category: 'Navigation',
            keywords: ['queue', 'processing', 'status'],
            action: () => dispatch('command', { type: 'navigate', to: 'queue' })
        },

        // Filter commands
        {
            id: 'filter-photos',
            title: 'Show Only Photos',
            description: 'Filter to show only photo images',
            icon: '📷',
            category: 'Filters',
            keywords: ['filter', 'photos', 'images'],
            action: () => dispatch('command', { type: 'filter', category: 'photo' })
        },
        {
            id: 'filter-screenshots',
            title: 'Show Only Screenshots',
            description: 'Filter to show only screenshots',
            icon: '🖥️',
            category: 'Filters',
            keywords: ['filter', 'screenshots', 'screen'],
            action: () => dispatch('command', { type: 'filter', category: 'screenshot' })
        },
        {
            id: 'filter-duplicates',
            title: 'Show Only Duplicates',
            description: 'Filter to show only duplicate images',
            icon: '👥',
            category: 'Filters',
            keywords: ['filter', 'duplicates', 'matches'],
            action: () => dispatch('command', { type: 'filter', type: 'duplicates' })
        },
        {
            id: 'clear-filters',
            title: 'Clear All Filters',
            description: 'Remove all active filters',
            icon: '🗑️',
            category: 'Filters',
            keywords: ['clear', 'filters', 'reset', 'all'],
            action: () => dispatch('command', { type: 'clear-filters' })
        }
    ];

    // Filter commands based on query
    $: {
        if (query.trim() === '') {
            filteredCommands = commands;
        } else {
            const searchTerms = query.toLowerCase().split(' ');
            filteredCommands = commands.filter(command => {
                const searchText = [
                    command.title,
                    command.description || '',
                    command.category,
                    ...command.keywords
                ].join(' ').toLowerCase();

                return searchTerms.every(term => searchText.includes(term));
            });
        }
        selectedIndex = 0;
    }

    // Group commands by category
    $: groupedCommands = filteredCommands.reduce((groups, command) => {
        if (!groups[command.category]) {
            groups[command.category] = [];
        }
        groups[command.category].push(command);
        return groups;
    }, {} as Record<string, Command[]>);

    onMount(() => {
        if (open && searchInput) {
            searchInput.focus();
        }
    });

    function handleKeyDown(event: KeyboardEvent) {
        switch (event.key) {
            case 'ArrowDown':
                event.preventDefault();
                selectedIndex = Math.min(filteredCommands.length - 1, selectedIndex + 1);
                scrollToSelected();
                break;
            case 'ArrowUp':
                event.preventDefault();
                selectedIndex = Math.max(0, selectedIndex - 1);
                scrollToSelected();
                break;
            case 'Enter':
                event.preventDefault();
                executeSelectedCommand();
                break;
            case 'Escape':
                event.preventDefault();
                close();
                break;
        }
    }

    function scrollToSelected() {
        const selectedElement = document.querySelector('.command-item.selected');
        selectedElement?.scrollIntoView({ block: 'nearest' });
    }

    function executeCommand(command: Command) {
        if (command.disabled) return;
        command.action();
        close();
    }

    function executeSelectedCommand() {
        if (filteredCommands[selectedIndex]) {
            executeCommand(filteredCommands[selectedIndex]);
        }
    }

    function close() {
        open = false;
        query = '';
        selectedIndex = 0;
    }

    function handleOverlayClick(event: MouseEvent) {
        if (event.target === event.currentTarget) {
            close();
        }
    }

    // Recent commands tracking
    let recentCommands: string[] = [];

    function addToRecent(commandId: string) {
        recentCommands = [commandId, ...recentCommands.filter(id => id !== commandId)].slice(0, 5);
        localStorage.setItem('photo-squirrel-recent-commands', JSON.stringify(recentCommands));
    }

    onMount(() => {
        try {
            const saved = localStorage.getItem('photo-squirrel-recent-commands');
            if (saved) {
                recentCommands = JSON.parse(saved);
            }
        } catch (e) {
            // Ignore parse errors
        }
    });

    $: recentCommandObjects = recentCommands
        .map(id => commands.find(cmd => cmd.id === id))
        .filter(cmd => cmd !== undefined) as Command[];

    function getCommandIndex(command: Command): number {
        return filteredCommands.findIndex(cmd => cmd.id === command.id);
    }
</script>

{#if open}
    <div
        class="command-palette-overlay"
        on:click={handleOverlayClick}
        on:keydown={handleKeyDown}
        role="presentation"
    >
        <div class="command-palette">
            <!-- Search input -->
            <div class="search-section">
                <div class="search-icon">🔍</div>
                <input
                    bind:this={searchInput}
                    bind:value={query}
                    class="search-input"
                    placeholder="Type a command or search..."
                    autocomplete="off"
                    spellcheck="false"
                />
                <div class="search-shortcut">⌘K</div>
            </div>

            <!-- Results -->
            <div class="results-section">
                {#if query.trim() === '' && recentCommandObjects.length > 0}
                    <!-- Recent commands -->
                    <div class="command-group">
                        <div class="group-title">Recent Commands</div>
                        {#each recentCommandObjects as command}
                            <button
                                class="command-item"
                                on:click={() => executeCommand(command)}
                            >
                                <div class="command-icon">{command.icon}</div>
                                <div class="command-content">
                                    <div class="command-title">{command.title}</div>
                                    {#if command.description}
                                        <div class="command-description">{command.description}</div>
                                    {/if}
                                </div>
                                {#if command.shortcut}
                                    <div class="command-shortcut">{command.shortcut}</div>
                                {/if}
                            </button>
                        {/each}
                    </div>
                {/if}

                {#if filteredCommands.length > 0}
                    <!-- Grouped commands -->
                    {#each Object.entries(groupedCommands) as [category, categoryCommands]}
                        <div class="command-group">
                            <div class="group-title">{category}</div>
                            {#each categoryCommands as command, index}
                                {@const globalIndex = getCommandIndex(command)}
                                <button
                                    class="command-item {globalIndex === selectedIndex ? 'selected' : ''} {command.disabled ? 'disabled' : ''}"
                                    on:click={() => executeCommand(command)}
                                    on:mouseenter={() => selectedIndex = globalIndex}
                                >
                                    <div class="command-icon">{command.icon}</div>
                                    <div class="command-content">
                                        <div class="command-title">{command.title}</div>
                                        {#if command.description}
                                            <div class="command-description">{command.description}</div>
                                        {/if}
                                    </div>
                                    {#if command.shortcut}
                                        <div class="command-shortcut">{command.shortcut}</div>
                                    {/if}
                                </button>
                            {/each}
                        </div>
                    {/each}
                {:else if query.trim() !== ''}
                    <!-- No results -->
                    <div class="no-results">
                        <div class="no-results-icon">🔍</div>
                        <div class="no-results-title">No commands found</div>
                        <div class="no-results-description">
                            Try a different search term
                        </div>
                    </div>
                {/if}
            </div>

            <!-- Footer -->
            <div class="footer">
                <div class="footer-left">
                    <span class="footer-shortcut">↑↓</span> Navigate
                    <span class="footer-shortcut">↵</span> Execute
                    <span class="footer-shortcut">ESC</span> Close
                </div>
                <div class="footer-right">
                    {filteredCommands.length} commands
                </div>
            </div>
        </div>
    </div>
{/if}

<style>
    .command-palette-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: rgba(0, 0, 0, 0.5);
        backdrop-filter: blur(4px);
        z-index: 10000;
        display: flex;
        align-items: flex-start;
        justify-content: center;
        padding: 20vh 20px 20px;
    }

    .command-palette {
        background: var(--surface-background);
        border: 1px solid var(--surface-200);
        border-radius: var(--radius-lg);
        box-shadow: var(--shadow-xl);
        width: 100%;
        max-width: 600px;
        max-height: 60vh;
        display: flex;
        flex-direction: column;
        overflow: hidden;
    }

    .search-section {
        display: flex;
        align-items: center;
        padding: 16px;
        border-bottom: 1px solid var(--surface-200);
        gap: 12px;
    }

    .search-icon {
        font-size: 18px;
        color: var(--text-tertiary);
    }

    .search-input {
        flex: 1;
        border: none;
        outline: none;
        background: none;
        font-size: 16px;
        color: var(--text-primary);
        font-family: var(--font-sans);
    }

    .search-input::placeholder {
        color: var(--text-tertiary);
    }

    .search-shortcut {
        font-size: 12px;
        color: var(--text-tertiary);
        background: var(--surface-200);
        padding: 2px 6px;
        border-radius: 4px;
        font-family: var(--font-mono);
    }

    .results-section {
        flex: 1;
        overflow-y: auto;
        padding: 8px 0;
    }

    .command-group {
        margin-bottom: 8px;
    }

    .group-title {
        padding: 8px 16px 4px;
        font-size: var(--text-xs);
        font-weight: 600;
        color: var(--text-tertiary);
        text-transform: uppercase;
        letter-spacing: 0.5px;
    }

    .command-item {
        width: 100%;
        display: flex;
        align-items: center;
        padding: 12px 16px;
        background: none;
        border: none;
        text-align: left;
        cursor: pointer;
        transition: background-color 0.2s ease;
        gap: 12px;
    }

    .command-item:hover,
    .command-item.selected {
        background: var(--surface-100);
    }

    .command-item.disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .command-icon {
        font-size: 20px;
        width: 24px;
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
    }

    .command-content {
        flex: 1;
        min-width: 0;
    }

    .command-title {
        font-size: var(--text-base);
        font-weight: 500;
        color: var(--text-primary);
        margin-bottom: 2px;
    }

    .command-description {
        font-size: var(--text-sm);
        color: var(--text-secondary);
        line-height: 1.4;
    }

    .command-shortcut {
        font-size: var(--text-xs);
        color: var(--text-tertiary);
        background: var(--surface-200);
        padding: 2px 6px;
        border-radius: 4px;
        font-family: var(--font-mono);
        flex-shrink: 0;
    }

    .no-results {
        display: flex;
        flex-direction: column;
        align-items: center;
        padding: 40px 20px;
        text-align: center;
    }

    .no-results-icon {
        font-size: 32px;
        margin-bottom: 12px;
        opacity: 0.5;
    }

    .no-results-title {
        font-size: var(--text-lg);
        font-weight: 600;
        color: var(--text-primary);
        margin-bottom: 4px;
    }

    .no-results-description {
        font-size: var(--text-sm);
        color: var(--text-secondary);
    }

    .footer {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 8px 16px;
        border-top: 1px solid var(--surface-200);
        background: var(--surface-1);
        font-size: var(--text-xs);
        color: var(--text-tertiary);
    }

    .footer-left {
        display: flex;
        align-items: center;
        gap: 12px;
    }

    .footer-shortcut {
        background: var(--surface-200);
        padding: 2px 4px;
        border-radius: 3px;
        font-family: var(--font-mono);
        font-weight: 500;
    }

    /* Responsive adjustments */
    @media (max-width: 768px) {
        .command-palette-overlay {
            padding: 10vh 12px 12px;
        }

        .command-palette {
            max-height: 80vh;
        }

        .search-section {
            padding: 12px;
        }

        .command-item {
            padding: 10px 12px;
        }

        .footer {
            padding: 6px 12px;
        }

        .footer-left {
            gap: 8px;
        }
    }
</style>