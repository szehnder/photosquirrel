// Cluster type definitions for TypeScript
export namespace app {
    export interface ClusterSummary {
        cluster_id: number;
        representative_image_id: number;
        representative_thumbnail: string;
        representative_filename: string;
        representative_filepath: string;
        size: number;
        confidence: number;
        status: string;
        scan_pass_id: number;
    }

    export interface ClusterDetails {
        cluster_id: number;
        members: any[]; // models.ImageFile[]
        confidence: number;
        status: string;
    }
}