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

<div 
    class="flex items-center justify-center text-xs leading-4 font-small rounded-md hover:bg-red-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 {color}"
    style="width: 32px; height: 32px; background-color: #590d82; padding: 2px; display: flex; align-items: center; justify-content: center;"
    on:click={handleClick}
    on:keydown={(e) => e.key === 'Enter' && handleClick()}
    tabindex="0"
    role="button"
    title={title}
>    
    <!-- {title} -->
    <Icon icon={icon} style="width: 20px; height: 20px;" />
</div> 