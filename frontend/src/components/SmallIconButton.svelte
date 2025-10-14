<script lang="ts">
    import Icon from '@iconify/svelte';

    export let title: string = '';
    export let onClick: () => void;
    export let icon: string = 'mdi:delete'; // Default to delete icon, but can be overridden
    export let color: string = 'text-red-700'; // Default color, can be overridden

    function handleClick() {
        onClick?.();
    }
</script>

<button
    class="icon-button {color}"
    on:click={handleClick}
    title={title}
>
    <Icon icon={icon} style="width: 20px; height: 20px;" />
</button>

<style>
    .icon-button {
        width: 32px;
        height: 32px;
        padding: 6px;
        display: flex;
        align-items: center;
        justify-content: center;
        border-radius: 0.375rem;
        border: none;
        cursor: pointer;
        transition: all 0.2s ease;
        background-color: transparent;
    }

    .icon-button:hover {
        background-color: rgba(255, 255, 255, 0.2);
    }

    .icon-button:focus {
        outline: none;
        ring: 2px;
        ring-offset: 2px;
    }
</style> 