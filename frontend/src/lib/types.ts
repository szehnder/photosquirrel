export interface ScanPass {
    id: number;
    created_at: string;
    updated_at: string;
    deleted_at: string | null;
    target: string;
    files_found: number;
    images_found: number;
    start_time: string;
    finished_time: string;
    duration: number;
    error_msg: string;
    image_files: any | null;
    archived_at: string | null;
    size_threshold: number;
    distance_threshold: number;
    concurrent_workers: number;
    potential_matches: number;
}

export interface PotentialMatchDetails {
    target_id: number;
    match_id: number;
    target_filename: string;
    match_filename: string;
    target_filepath: string;
    match_filepath: string;
    target_filesize: number;
    match_filesize: number;
    target_extension: string;
    match_extension: string;
    target_scan_pass_id: number;
    match_scan_pass_id: number;
    target_hash: string;
    match_hash: string;
    target_hashkind: string;
    match_hashkind: string;
    target_base64?: string;
    match_base64?: string;
}

export interface ConfigResponse {
    ConcurrentWorkers: number;
    DistanceThreshold: number;
    SizeThreshold: number;
    PSQL: {
        Host: string;
        Port: string;
        Database: string;
        Options: string;
    };
    Redis: {
        Host: string;
        Port: string;
    };
    Error?: string;
} 