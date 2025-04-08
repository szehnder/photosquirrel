declare module 'svelte-routing' {
    import { SvelteComponent } from 'svelte';
    
    export class Router extends SvelteComponent {}
    export class Route extends SvelteComponent {
        path: string;
        component: typeof SvelteComponent;
    }
} 