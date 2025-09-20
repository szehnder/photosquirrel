// Virtual scrolling optimization for large image grids

export interface VirtualScrollConfig {
    itemHeight: number;
    bufferSize: number;
    overscan: number;
    dynamicHeight: boolean;
    containerHeight: number;
    totalItems: number;
}

export interface VirtualScrollState {
    scrollTop: number;
    visibleStart: number;
    visibleEnd: number;
    bufferedStart: number;
    bufferedEnd: number;
    totalHeight: number;
}

export class VirtualScrollManager {
    private config: VirtualScrollConfig;
    private state: VirtualScrollState;
    private itemHeights: Map<number, number> = new Map();
    private intersectionObserver?: IntersectionObserver;
    private performanceMonitor: PerformanceMonitor;

    constructor(config: VirtualScrollConfig) {
        this.config = config;
        this.state = this.calculateInitialState();
        this.performanceMonitor = new PerformanceMonitor();
        this.setupIntersectionObserver();
    }

    private calculateInitialState(): VirtualScrollState {
        const visibleCount = Math.ceil(this.config.containerHeight / this.config.itemHeight);
        const bufferedCount = Math.min(this.config.bufferSize, visibleCount);

        return {
            scrollTop: 0,
            visibleStart: 0,
            visibleEnd: visibleCount,
            bufferedStart: 0,
            bufferedEnd: visibleCount + bufferedCount,
            totalHeight: this.config.totalItems * this.config.itemHeight
        };
    }

    private setupIntersectionObserver(): void {
        if (typeof IntersectionObserver === 'undefined') return;

        this.intersectionObserver = new IntersectionObserver(
            (entries) => {
                entries.forEach((entry) => {
                    const index = parseInt(entry.target.getAttribute('data-index') || '0');

                    if (this.config.dynamicHeight) {
                        this.updateItemHeight(index, entry.boundingClientRect.height);
                    }

                    // Predictive prefetching
                    if (entry.isIntersecting) {
                        this.performanceMonitor.recordVisibleItem(index);
                        this.prefetchNearbyItems(index);
                    }
                });
            },
            {
                rootMargin: `${this.config.overscan}px`,
                threshold: [0, 0.1, 0.5, 1.0]
            }
        );
    }

    public updateScroll(scrollTop: number): VirtualScrollState {
        const startTime = performance.now();

        this.state.scrollTop = scrollTop;

        if (this.config.dynamicHeight) {
            this.calculateDynamicRange();
        } else {
            this.calculateFixedRange();
        }

        this.performanceMonitor.recordScrollUpdate(performance.now() - startTime);
        return { ...this.state };
    }

    private calculateFixedRange(): void {
        const { itemHeight, bufferSize, overscan, totalItems } = this.config;
        const { scrollTop } = this.state;

        const visibleStart = Math.floor(scrollTop / itemHeight);
        const visibleEnd = Math.min(
            visibleStart + Math.ceil(this.config.containerHeight / itemHeight),
            totalItems
        );

        // Add buffer and overscan
        const bufferedStart = Math.max(0, visibleStart - bufferSize - overscan);
        const bufferedEnd = Math.min(totalItems, visibleEnd + bufferSize + overscan);

        this.state.visibleStart = visibleStart;
        this.state.visibleEnd = visibleEnd;
        this.state.bufferedStart = bufferedStart;
        this.state.bufferedEnd = bufferedEnd;
        this.state.totalHeight = totalItems * itemHeight;
    }

    private calculateDynamicRange(): void {
        const { scrollTop, containerHeight } = this.config;
        let currentTop = 0;
        let visibleStart = 0;
        let visibleEnd = 0;

        // Find visible start
        for (let i = 0; i < this.config.totalItems; i++) {
            const height = this.getItemHeight(i);
            if (currentTop + height > scrollTop) {
                visibleStart = i;
                break;
            }
            currentTop += height;
        }

        // Find visible end
        const visibleBottom = scrollTop + containerHeight;
        for (let i = visibleStart; i < this.config.totalItems; i++) {
            currentTop += this.getItemHeight(i);
            if (currentTop >= visibleBottom) {
                visibleEnd = i + 1;
                break;
            }
        }

        // Apply buffer and overscan
        const bufferedStart = Math.max(0, visibleStart - this.config.bufferSize);
        const bufferedEnd = Math.min(this.config.totalItems, visibleEnd + this.config.bufferSize);

        this.state.visibleStart = visibleStart;
        this.state.visibleEnd = visibleEnd;
        this.state.bufferedStart = bufferedStart;
        this.state.bufferedEnd = bufferedEnd;
        this.state.totalHeight = this.calculateTotalHeight();
    }

    private getItemHeight(index: number): number {
        return this.itemHeights.get(index) || this.config.itemHeight;
    }

    private updateItemHeight(index: number, height: number): void {
        if (this.itemHeights.get(index) !== height) {
            this.itemHeights.set(index, height);
            this.state.totalHeight = this.calculateTotalHeight();
        }
    }

    private calculateTotalHeight(): number {
        if (!this.config.dynamicHeight) {
            return this.config.totalItems * this.config.itemHeight;
        }

        let total = 0;
        for (let i = 0; i < this.config.totalItems; i++) {
            total += this.getItemHeight(i);
        }
        return total;
    }

    private prefetchNearbyItems(index: number): void {
        const prefetchRange = 10; // Prefetch 10 items ahead
        const startIndex = Math.max(0, index - prefetchRange);
        const endIndex = Math.min(this.config.totalItems, index + prefetchRange);

        // Trigger prefetch event (to be handled by parent component)
        window.dispatchEvent(new CustomEvent('virtual-scroll-prefetch', {
            detail: { startIndex, endIndex }
        }));
    }

    public observeItem(element: HTMLElement, index: number): void {
        if (this.intersectionObserver) {
            element.setAttribute('data-index', index.toString());
            this.intersectionObserver.observe(element);
        }
    }

    public unobserveItem(element: HTMLElement): void {
        if (this.intersectionObserver) {
            this.intersectionObserver.unobserve(element);
        }
    }

    public getVisibleRange(): { start: number; end: number } {
        return {
            start: this.state.bufferedStart,
            end: this.state.bufferedEnd
        };
    }

    public getMetrics(): VirtualScrollMetrics {
        return this.performanceMonitor.getMetrics();
    }

    public destroy(): void {
        if (this.intersectionObserver) {
            this.intersectionObserver.disconnect();
        }
    }
}

interface VirtualScrollMetrics {
    averageScrollUpdateTime: number;
    visibleItemsCount: number;
    prefetchHitRate: number;
    memoryUsage: number;
}

class PerformanceMonitor {
    private scrollUpdateTimes: number[] = [];
    private visibleItems: Set<number> = new Set();
    private prefetchRequests: number = 0;
    private prefetchHits: number = 0;

    recordScrollUpdate(duration: number): void {
        this.scrollUpdateTimes.push(duration);
        // Keep only last 100 measurements
        if (this.scrollUpdateTimes.length > 100) {
            this.scrollUpdateTimes.shift();
        }
    }

    recordVisibleItem(index: number): void {
        this.visibleItems.add(index);
    }

    recordPrefetchRequest(): void {
        this.prefetchRequests++;
    }

    recordPrefetchHit(): void {
        this.prefetchHits++;
    }

    getMetrics(): VirtualScrollMetrics {
        const averageScrollUpdateTime = this.scrollUpdateTimes.length > 0
            ? this.scrollUpdateTimes.reduce((a, b) => a + b, 0) / this.scrollUpdateTimes.length
            : 0;

        const prefetchHitRate = this.prefetchRequests > 0
            ? this.prefetchHits / this.prefetchRequests
            : 0;

        return {
            averageScrollUpdateTime,
            visibleItemsCount: this.visibleItems.size,
            prefetchHitRate,
            memoryUsage: this.estimateMemoryUsage()
        };
    }

    private estimateMemoryUsage(): number {
        // Rough estimate of memory usage in bytes
        return (
            this.scrollUpdateTimes.length * 8 + // 8 bytes per number
            this.visibleItems.size * 4 + // 4 bytes per integer
            32 // Fixed overhead
        );
    }
}

// Smooth scrolling utility with momentum
export class SmoothScroller {
    private element: HTMLElement;
    private isScrolling: boolean = false;
    private momentum: number = 0;
    private lastScrollTop: number = 0;
    private animationId?: number;

    constructor(element: HTMLElement) {
        this.element = element;
        this.setupEventListeners();
    }

    private setupEventListeners(): void {
        this.element.addEventListener('wheel', this.handleWheel.bind(this));
        this.element.addEventListener('scroll', this.handleScroll.bind(this));
    }

    private handleWheel(event: WheelEvent): void {
        event.preventDefault();

        const delta = event.deltaY;
        this.momentum += delta * 0.3; // Damping factor

        if (!this.isScrolling) {
            this.startMomentumScroll();
        }
    }

    private handleScroll(): void {
        this.lastScrollTop = this.element.scrollTop;
    }

    private startMomentumScroll(): void {
        this.isScrolling = true;
        this.animateMomentum();
    }

    private animateMomentum(): void {
        if (Math.abs(this.momentum) < 0.5) {
            this.isScrolling = false;
            this.momentum = 0;
            return;
        }

        const newScrollTop = this.element.scrollTop + this.momentum;
        const maxScrollTop = this.element.scrollHeight - this.element.clientHeight;

        this.element.scrollTop = Math.max(0, Math.min(newScrollTop, maxScrollTop));

        // Apply friction
        this.momentum *= 0.92;

        this.animationId = requestAnimationFrame(() => this.animateMomentum());
    }

    public scrollToIndex(index: number, itemHeight: number, smooth: boolean = true): void {
        const targetScrollTop = index * itemHeight;

        if (smooth) {
            this.smoothScrollTo(targetScrollTop);
        } else {
            this.element.scrollTop = targetScrollTop;
        }
    }

    private smoothScrollTo(targetScrollTop: number): void {
        const startScrollTop = this.element.scrollTop;
        const distance = targetScrollTop - startScrollTop;
        const duration = 300; // ms
        const startTime = performance.now();

        const animate = (currentTime: number) => {
            const elapsed = currentTime - startTime;
            const progress = Math.min(elapsed / duration, 1);

            // Easing function (ease-out-cubic)
            const eased = 1 - Math.pow(1 - progress, 3);

            this.element.scrollTop = startScrollTop + (distance * eased);

            if (progress < 1) {
                requestAnimationFrame(animate);
            }
        };

        requestAnimationFrame(animate);
    }

    public destroy(): void {
        if (this.animationId) {
            cancelAnimationFrame(this.animationId);
        }
        this.element.removeEventListener('wheel', this.handleWheel);
        this.element.removeEventListener('scroll', this.handleScroll);
    }
}