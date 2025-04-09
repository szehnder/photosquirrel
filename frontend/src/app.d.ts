/// <reference types="@sveltejs/kit" />

declare module '$lib/api' {
    export const api: {
        getScanPasses(): Promise<ScanPass[]>;
        getScanPassDetails(id: number): Promise<ScanPass>;
        getPotentialMatches(scanPassId: number): Promise<PotentialMatchDetails[]>;
        ignorePotentialMatch(matchId: number): Promise<void>;
        archivePotentialMatch(matchId: number): Promise<void>;
    };
}

declare module '$lib/types' {
    export interface ScanPass {
        id: number;
        target: string;
        files_found: number;
        images_found: number;
        start_time: string;
        finished_time: string;
        error_msg: string;
        archived_at: string | null;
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
}

declare global {
    interface Window {
        go: {
            main: {
                App: {
                    GetScanPasses(): Promise<ScanPass[]>;
                    GetScanPassDetails(id: number): Promise<ScanPass>;
                    GetPotentialMatches(scanPassID: number): Promise<PotentialMatchDetails[]>;
                    IgnorePotentialMatch(matchID: number): Promise<void>;
                    ArchivePotentialMatch(matchID: number): Promise<void>;
                    DeleteScanPass(id: number): Promise<void>;
                    GetConfig(): Promise<ConfigResponse>;
                };
            };
        };
    }
} 