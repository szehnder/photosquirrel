// Progressive image loading with caching and optimization

export interface ImageLoadConfig {
    enableLazyLoading: boolean;
    enableProgressiveLoading: boolean;
    enableWebP: boolean;
    enableCaching: boolean;
    placeholderQuality: number;
    preloadDistance: number;
    maxConcurrentLoads: number;
    retryAttempts: number;
    cacheSize: number; // MB
}

export interface ImageSource {
    src: string;
    thumbnail?: string;
    webp?: string;
    placeholder?: string;
    width?: number;
    height?: number;
    size?: number;
}

export class OptimizedImageLoader {
    private config: ImageLoadConfig;
    private loadQueue: LoadTask[] = [];
    private activeLoads: Set<string> = new Set();
    private imageCache: Map<string, CachedImage> = new Map();
    private intersectionObserver?: IntersectionObserver;
    private memoryManager: ImageMemoryManager;

    constructor(config: ImageLoadConfig) {
        this.config = config;
        this.memoryManager = new ImageMemoryManager(config.cacheSize);
        this.setupIntersectionObserver();
        this.startLoadQueue();
    }

    private setupIntersectionObserver(): void {
        if (!this.config.enableLazyLoading || typeof IntersectionObserver === 'undefined') {
            return;
        }

        this.intersectionObserver = new IntersectionObserver(
            (entries) => {
                entries.forEach((entry) => {
                    if (entry.isIntersecting) {
                        const img = entry.target as HTMLImageElement;
                        const src = img.dataset.src;
                        if (src) {
                            this.loadImage(src, {
                                element: img,
                                priority: this.calculatePriority(entry)
                            });
                        }
                    }
                });
            },
            {
                rootMargin: `${this.config.preloadDistance}px`,
                threshold: [0, 0.1]
            }
        );
    }

    public loadImage(src: string, options: LoadOptions = {}): Promise<HTMLImageElement> {
        return new Promise((resolve, reject) => {
            // Check cache first
            const cached = this.getCachedImage(src);
            if (cached) {
                this.applyCachedImage(cached, options.element);
                resolve(cached.element);
                return;
            }

            // Add to load queue
            const task: LoadTask = {
                src,
                options,
                resolve,
                reject,
                priority: options.priority || 0,
                timestamp: Date.now(),
                retryCount: 0
            };

            this.addToQueue(task);
        });
    }

    private addToQueue(task: LoadTask): void {
        // Insert task in priority order
        const insertIndex = this.loadQueue.findIndex(t => t.priority < task.priority);
        if (insertIndex === -1) {
            this.loadQueue.push(task);
        } else {
            this.loadQueue.splice(insertIndex, 0, task);
        }
    }

    private startLoadQueue(): void {
        setInterval(() => {
            this.processQueue();
        }, 16); // ~60fps
    }

    private processQueue(): void {
        while (
            this.loadQueue.length > 0 &&
            this.activeLoads.size < this.config.maxConcurrentLoads
        ) {
            const task = this.loadQueue.shift()!;
            this.executeLoadTask(task);
        }
    }

    private async executeLoadTask(task: LoadTask): Promise<void> {
        if (this.activeLoads.has(task.src)) {
            return; // Already loading
        }

        this.activeLoads.add(task.src);

        try {
            const result = await this.performLoad(task);
            this.cacheImage(task.src, result);
            task.resolve(result);
        } catch (error) {
            if (task.retryCount < this.config.retryAttempts) {
                task.retryCount++;
                // Exponential backoff
                setTimeout(() => {
                    this.addToQueue(task);
                }, Math.pow(2, task.retryCount) * 1000);
            } else {
                task.reject(error);
            }
        } finally {
            this.activeLoads.delete(task.src);
        }
    }

    private async performLoad(task: LoadTask): Promise<HTMLImageElement> {
        const { src, options } = task;
        const imageSource = this.resolveImageSource(src);

        // Start with placeholder if progressive loading is enabled
        if (this.config.enableProgressiveLoading && imageSource.placeholder) {
            this.loadPlaceholder(imageSource.placeholder, options.element);
        }

        // Load thumbnail first for progressive enhancement
        if (imageSource.thumbnail && options.element) {
            try {
                await this.loadImageSrc(imageSource.thumbnail);
                options.element.src = imageSource.thumbnail;
                options.element.classList.add('loading-thumbnail');
            } catch (error) {
                console.warn('Thumbnail load failed:', error);
            }
        }

        // Load full resolution image
        const fullImage = await this.loadImageSrc(imageSource.src);

        if (options.element) {
            this.applyImageToElement(fullImage, options.element);
        }

        return fullImage;
    }

    private resolveImageSource(src: string): ImageSource {
        // Determine optimal image format
        const source: ImageSource = { src };

        if (this.config.enableWebP && this.supportsWebP()) {
            source.webp = this.convertToWebP(src);
        }

        // Generate responsive image URLs
        source.thumbnail = this.generateThumbnailUrl(src);
        source.placeholder = this.generatePlaceholderUrl(src);

        return source;
    }

    private loadImageSrc(src: string): Promise<HTMLImageElement> {
        return new Promise((resolve, reject) => {
            const img = new Image();

            img.onload = () => {
                resolve(img);
            };

            img.onerror = () => {
                reject(new Error(`Failed to load image: ${src}`));
            };

            // Set loading attribute for native lazy loading fallback
            img.loading = 'lazy';
            img.src = src;
        });
    }

    private loadPlaceholder(placeholderSrc: string, element?: HTMLImageElement): void {
        if (!element) return;

        const canvas = document.createElement('canvas');
        const ctx = canvas.getContext('2d');

        if (!ctx) return;

        // Create a simple placeholder with blur effect
        canvas.width = 40;
        canvas.height = 40;

        const img = new Image();
        img.onload = () => {
            ctx.filter = 'blur(2px)';
            ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
            element.src = canvas.toDataURL();
            element.classList.add('loading-placeholder');
        };

        img.src = placeholderSrc;
    }

    private applyImageToElement(img: HTMLImageElement, element: HTMLImageElement): void {
        // Smooth transition from placeholder/thumbnail to full image
        const newImg = img.cloneNode() as HTMLImageElement;
        newImg.style.opacity = '0';
        newImg.style.transition = 'opacity 0.3s ease-in-out';

        element.parentNode?.insertBefore(newImg, element.nextSibling);

        requestAnimationFrame(() => {
            newImg.style.opacity = '1';
            element.style.opacity = '0';

            setTimeout(() => {
                element.src = img.src;
                element.style.opacity = '1';
                element.classList.remove('loading-placeholder', 'loading-thumbnail');
                newImg.remove();
            }, 300);
        });
    }

    private calculatePriority(entry: IntersectionObserverEntry): number {
        // Higher priority for more visible elements
        const visibilityRatio = entry.intersectionRatio;
        const distanceFromViewport = entry.boundingClientRect.top;

        let priority = visibilityRatio * 100;

        // Boost priority for items closer to viewport
        if (distanceFromViewport < 100) {
            priority += 50;
        }

        return priority;
    }

    private getCachedImage(src: string): CachedImage | null {
        const cached = this.imageCache.get(src);
        if (cached && !this.isCacheExpired(cached)) {
            return cached;
        }
        return null;
    }

    private cacheImage(src: string, element: HTMLImageElement): void {
        // Check memory limits
        if (!this.memoryManager.canCache(src, element)) {
            return;
        }

        const cached: CachedImage = {
            src,
            element: element.cloneNode() as HTMLImageElement,
            timestamp: Date.now(),
            size: this.estimateImageSize(element)
        };

        this.imageCache.set(src, cached);
        this.memoryManager.addToCache(src, cached.size);
    }

    private applyCachedImage(cached: CachedImage, element?: HTMLImageElement): void {
        if (!element) return;

        element.src = cached.element.src;
        element.width = cached.element.width;
        element.height = cached.element.height;
    }

    private isCacheExpired(cached: CachedImage): boolean {
        const maxAge = 30 * 60 * 1000; // 30 minutes
        return Date.now() - cached.timestamp > maxAge;
    }

    private estimateImageSize(img: HTMLImageElement): number {
        // Rough estimate: width * height * 4 bytes per pixel (RGBA)
        return img.width * img.height * 4;
    }

    private supportsWebP(): boolean {
        const canvas = document.createElement('canvas');
        canvas.width = 1;
        canvas.height = 1;
        return canvas.toDataURL('image/webp').indexOf('image/webp') === 5;
    }

    private convertToWebP(src: string): string {
        // Convert URL to WebP variant (this would be handled by the server)
        return src.replace(/\.(jpg|jpeg|png)$/i, '.webp');
    }

    private generateThumbnailUrl(src: string): string {
        // Generate thumbnail URL (this would be handled by the server)
        const url = new URL(src, window.location.origin);
        url.searchParams.set('thumbnail', 'true');
        url.searchParams.set('size', '200');
        return url.toString();
    }

    private generatePlaceholderUrl(src: string): string {
        // Generate ultra-low quality placeholder
        const url = new URL(src, window.location.origin);
        url.searchParams.set('placeholder', 'true');
        url.searchParams.set('quality', this.config.placeholderQuality.toString());
        return url.toString();
    }

    public observeElement(element: HTMLImageElement): void {
        if (this.intersectionObserver) {
            this.intersectionObserver.observe(element);
        }
    }

    public unobserveElement(element: HTMLImageElement): void {
        if (this.intersectionObserver) {
            this.intersectionObserver.unobserve(element);
        }
    }

    public preloadImages(sources: string[]): Promise<HTMLImageElement[]> {
        const promises = sources.map(src =>
            this.loadImage(src, { priority: -10 }) // Low priority preload
        );
        return Promise.all(promises);
    }

    public clearCache(): void {
        this.imageCache.clear();
        this.memoryManager.clearCache();
    }

    public getCacheStats(): CacheStats {
        return {
            size: this.imageCache.size,
            memoryUsage: this.memoryManager.getCurrentUsage(),
            maxMemory: this.memoryManager.getMaxSize(),
            hitRate: this.memoryManager.getHitRate()
        };
    }

    public destroy(): void {
        if (this.intersectionObserver) {
            this.intersectionObserver.disconnect();
        }
        this.clearCache();
    }
}

interface LoadTask {
    src: string;
    options: LoadOptions;
    resolve: (img: HTMLImageElement) => void;
    reject: (error: Error) => void;
    priority: number;
    timestamp: number;
    retryCount: number;
}

interface LoadOptions {
    element?: HTMLImageElement;
    priority?: number;
}

interface CachedImage {
    src: string;
    element: HTMLImageElement;
    timestamp: number;
    size: number;
}

interface CacheStats {
    size: number;
    memoryUsage: number;
    maxMemory: number;
    hitRate: number;
}

class ImageMemoryManager {
    private maxSizeBytes: number;
    private currentUsage: number = 0;
    private cacheAccesses: number = 0;
    private cacheHits: number = 0;

    constructor(maxSizeMB: number) {
        this.maxSizeBytes = maxSizeMB * 1024 * 1024;
    }

    canCache(src: string, element: HTMLImageElement): boolean {
        const imageSize = this.estimateImageSize(element);
        return this.currentUsage + imageSize <= this.maxSizeBytes;
    }

    addToCache(src: string, size: number): void {
        this.currentUsage += size;
    }

    removeFromCache(src: string, size: number): void {
        this.currentUsage = Math.max(0, this.currentUsage - size);
    }

    recordCacheAccess(hit: boolean): void {
        this.cacheAccesses++;
        if (hit) {
            this.cacheHits++;
        }
    }

    getCurrentUsage(): number {
        return this.currentUsage;
    }

    getMaxSize(): number {
        return this.maxSizeBytes;
    }

    getHitRate(): number {
        return this.cacheAccesses > 0 ? this.cacheHits / this.cacheAccesses : 0;
    }

    clearCache(): void {
        this.currentUsage = 0;
    }

    private estimateImageSize(element: HTMLImageElement): number {
        return element.width * element.height * 4;
    }
}

// Default configuration for optimal performance
export const defaultImageLoadConfig: ImageLoadConfig = {
    enableLazyLoading: true,
    enableProgressiveLoading: true,
    enableWebP: true,
    enableCaching: true,
    placeholderQuality: 10,
    preloadDistance: 200,
    maxConcurrentLoads: 6,
    retryAttempts: 3,
    cacheSize: 100 // 100MB
};