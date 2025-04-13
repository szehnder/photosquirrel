import type { models } from '../wailsjs/go/models';

export interface PotentialMatch {
    sourceImage: string;
    targetImage: string;
    confidence: number;
    originalMatch: models.PotentialMatchDetails;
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
    target_exif_data: number[];
    match_exif_data: number[];
    target_hash: string;
    match_hash: string;
    target_hashkind: string;
    match_hashkind: string;
    target_base64: string;
    match_base64: string;
    confidence: number;
} 