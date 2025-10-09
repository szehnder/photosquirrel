/* Do not change, this code is generated from Golang structs */


export class Time {


    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);

    }
}
export class Decimal {


    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);

    }
}
export class ImageFile {
    ID: number;
    CreatedAt: number;
    UpdatedAt: number;
    filename: string;
    file_path: string;
    thumbnail_base64: string;
    file_size: number;
    image_hash: string;
    hash_kind: number;
    hash_error?: string;
    modified_at: number;
    extension: string;
    scan_pass_id: number;
    decode_error?: string;
    exif_error?: string;
    exif_data: number[];
    uuid: number[];
    width?: number;
    height?: number;
    aspect_ratio?: string;
    status: string;
    classification?: string;
    is_flagged: boolean;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.ID = source["ID"];
        this.CreatedAt = source["CreatedAt"];
        this.UpdatedAt = source["UpdatedAt"];
        this.filename = source["filename"];
        this.file_path = source["file_path"];
        this.thumbnail_base64 = source["thumbnail_base64"];
        this.file_size = source["file_size"];
        this.image_hash = source["image_hash"];
        this.hash_kind = source["hash_kind"];
        this.hash_error = source["hash_error"];
        this.modified_at = source["modified_at"];
        this.extension = source["extension"];
        this.scan_pass_id = source["scan_pass_id"];
        this.decode_error = source["decode_error"];
        this.exif_error = source["exif_error"];
        this.exif_data = source["exif_data"];
        this.uuid = source["uuid"];
        this.width = source["width"];
        this.height = source["height"];
        this.aspect_ratio = source["aspect_ratio"];
        this.status = source["status"];
        this.classification = source["classification"];
        this.is_flagged = source["is_flagged"];
    }
}
export class PotentialMatch {
    ID: number;
    CreatedAt: number;
    UpdatedAt: number;
    target: number;
    match: number;
    confidence: number;
    match_details: number[];
    ignored_at?: number;
    archived_at?: number;
    selected_image_id?: number;
    moved_image_id?: number;
    decision_type?: string;
    decision_made_at?: number;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.ID = source["ID"];
        this.CreatedAt = source["CreatedAt"];
        this.UpdatedAt = source["UpdatedAt"];
        this.target = source["target"];
        this.match = source["match"];
        this.confidence = source["confidence"];
        this.match_details = source["match_details"];
        this.ignored_at = source["ignored_at"];
        this.archived_at = source["archived_at"];
        this.selected_image_id = source["selected_image_id"];
        this.moved_image_id = source["moved_image_id"];
        this.decision_type = source["decision_type"];
        this.decision_made_at = source["decision_made_at"];
    }
}
export class ScanPass {
    id: number;
    CreatedAt: number;
    UpdatedAt: number;
    target: string;
    files_found: number;
    images_found: number;
    start_time: number;
    finished_time: number;
    duration: number;
    error_msg: string;
    image_files: ImageFile[];
    archived_at?: number;
    size_threshold: number;
    distance_threshold: number;
    concurrent_workers: number;
    potential_matches: number;
    previous_scan_id?: number;
    scan_type: string;
    baseline_created: boolean;
    images_processed: number;
    status: string;
    current_step: string;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.id = source["id"];
        this.CreatedAt = source["CreatedAt"];
        this.UpdatedAt = source["UpdatedAt"];
        this.target = source["target"];
        this.files_found = source["files_found"];
        this.images_found = source["images_found"];
        this.start_time = source["start_time"];
        this.finished_time = source["finished_time"];
        this.duration = source["duration"];
        this.error_msg = source["error_msg"];
        this.image_files = this.convertValues(source["image_files"], ImageFile);
        this.archived_at = source["archived_at"];
        this.size_threshold = source["size_threshold"];
        this.distance_threshold = source["distance_threshold"];
        this.concurrent_workers = source["concurrent_workers"];
        this.potential_matches = source["potential_matches"];
        this.previous_scan_id = source["previous_scan_id"];
        this.scan_type = source["scan_type"];
        this.baseline_created = source["baseline_created"];
        this.images_processed = source["images_processed"];
        this.status = source["status"];
        this.current_step = source["current_step"];
    }

	convertValues(a: any, classs: any, asMap: boolean = false): any {
	    if (!a) {
	        return a;
	    }
	    if (Array.isArray(a)) {
	        return (a as any[]).map(elem => this.convertValues(elem, classs));
	    } else if ("object" === typeof a) {
	        if (asMap) {
	            for (const key of Object.keys(a)) {
	                a[key] = new classs(a[key]);
	            }
	            return a;
	        }
	        return new classs(a);
	    }
	    return a;
	}
}
export class PotentialMatchDetails {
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
    target_width?: number;
    target_height?: number;
    match_width?: number;
    match_height?: number;
    confidence: number;
    match_details: number[];
    target_base64: string;
    match_base64: string;
    selected_image_id?: number;
    moved_image_id?: number;
    decision_type?: string;
    decision_made_at?: string;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.target_id = source["target_id"];
        this.match_id = source["match_id"];
        this.target_filename = source["target_filename"];
        this.match_filename = source["match_filename"];
        this.target_filepath = source["target_filepath"];
        this.match_filepath = source["match_filepath"];
        this.target_filesize = source["target_filesize"];
        this.match_filesize = source["match_filesize"];
        this.target_extension = source["target_extension"];
        this.match_extension = source["match_extension"];
        this.target_scan_pass_id = source["target_scan_pass_id"];
        this.match_scan_pass_id = source["match_scan_pass_id"];
        this.target_exif_data = source["target_exif_data"];
        this.match_exif_data = source["match_exif_data"];
        this.target_hash = source["target_hash"];
        this.match_hash = source["match_hash"];
        this.target_hashkind = source["target_hashkind"];
        this.match_hashkind = source["match_hashkind"];
        this.target_width = source["target_width"];
        this.target_height = source["target_height"];
        this.match_width = source["match_width"];
        this.match_height = source["match_height"];
        this.confidence = source["confidence"];
        this.match_details = source["match_details"];
        this.target_base64 = source["target_base64"];
        this.match_base64 = source["match_base64"];
        this.selected_image_id = source["selected_image_id"];
        this.moved_image_id = source["moved_image_id"];
        this.decision_type = source["decision_type"];
        this.decision_made_at = source["decision_made_at"];
    }
}
export class GetScanImagesResponse {
    images: ImageFile[];
    total: number;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.images = this.convertValues(source["images"], ImageFile);
        this.total = source["total"];
    }

	convertValues(a: any, classs: any, asMap: boolean = false): any {
	    if (!a) {
	        return a;
	    }
	    if (Array.isArray(a)) {
	        return (a as any[]).map(elem => this.convertValues(elem, classs));
	    } else if ("object" === typeof a) {
	        if (asMap) {
	            for (const key of Object.keys(a)) {
	                a[key] = new classs(a[key]);
	            }
	            return a;
	        }
	        return new classs(a);
	    }
	    return a;
	}
}
export class AppSettings {
    id: number;
    created_at: number;
    updated_at: number;
    classification_provider: string;
    classification_base_url: string;
    classification_model: string;
    classification_max_retries: number;
    classification_timeout: number;
    concurrent_workers: number;
    distance_threshold: number;
    size_threshold: number;
    hash_algorithm: string;
    log_level: string;
    log_path: string;
    extra_config: number[];

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.id = source["id"];
        this.created_at = source["created_at"];
        this.updated_at = source["updated_at"];
        this.classification_provider = source["classification_provider"];
        this.classification_base_url = source["classification_base_url"];
        this.classification_model = source["classification_model"];
        this.classification_max_retries = source["classification_max_retries"];
        this.classification_timeout = source["classification_timeout"];
        this.concurrent_workers = source["concurrent_workers"];
        this.distance_threshold = source["distance_threshold"];
        this.size_threshold = source["size_threshold"];
        this.hash_algorithm = source["hash_algorithm"];
        this.log_level = source["log_level"];
        this.log_path = source["log_path"];
        this.extra_config = source["extra_config"];
    }
}
export class ClassificationConfig {
    provider: string;
    api_key?: string;
    base_url?: string;
    model?: string;
    max_retries: number;
    timeout: number;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.provider = source["provider"];
        this.api_key = source["api_key"];
        this.base_url = source["base_url"];
        this.model = source["model"];
        this.max_retries = source["max_retries"];
        this.timeout = source["timeout"];
    }
}
export class FolderScanHistory {
    id: number;
    CreatedAt: number;
    UpdatedAt: number;
    folder_path: string;
    last_scan_id: number;
    last_scan_date: number;
    file_count: number;
    image_count: number;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.id = source["id"];
        this.CreatedAt = source["CreatedAt"];
        this.UpdatedAt = source["UpdatedAt"];
        this.folder_path = source["folder_path"];
        this.last_scan_id = source["last_scan_id"];
        this.last_scan_date = source["last_scan_date"];
        this.file_count = source["file_count"];
        this.image_count = source["image_count"];
    }
}
export class ChangeSummary {
    new_count: number;
    modified_count: number;
    deleted_count: number;
    unchanged_count: number;
    total_files: number;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.new_count = source["new_count"];
        this.modified_count = source["modified_count"];
        this.deleted_count = source["deleted_count"];
        this.unchanged_count = source["unchanged_count"];
        this.total_files = source["total_files"];
    }
}
export class FileInfo {
    path: string;
    size: number;
    modified_at: number;
    extension: string;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.path = source["path"];
        this.size = source["size"];
        this.modified_at = source["modified_at"];
        this.extension = source["extension"];
    }
}
export class FileChangeReport {
    new_files: FileInfo[];
    modified_files: FileInfo[];
    deleted_files: ImageFile[];
    unchanged_files: ImageFile[];
    summary: ChangeSummary;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.new_files = this.convertValues(source["new_files"], FileInfo);
        this.modified_files = this.convertValues(source["modified_files"], FileInfo);
        this.deleted_files = this.convertValues(source["deleted_files"], ImageFile);
        this.unchanged_files = this.convertValues(source["unchanged_files"], ImageFile);
        this.summary = this.convertValues(source["summary"], ChangeSummary);
    }

	convertValues(a: any, classs: any, asMap: boolean = false): any {
	    if (!a) {
	        return a;
	    }
	    if (Array.isArray(a)) {
	        return (a as any[]).map(elem => this.convertValues(elem, classs));
	    } else if ("object" === typeof a) {
	        if (asMap) {
	            for (const key of Object.keys(a)) {
	                a[key] = new classs(a[key]);
	            }
	            return a;
	        }
	        return new classs(a);
	    }
	    return a;
	}
}


export class ScanOptions {
    scan_type: string;
    size_threshold?: number;
    enable_classification?: boolean;
    force_reprocess: boolean;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.scan_type = source["scan_type"];
        this.size_threshold = source["size_threshold"];
        this.enable_classification = source["enable_classification"];
        this.force_reprocess = source["force_reprocess"];
    }
}
export class ScanPreview {
    folder_path: string;
    previous_scan?: ScanPass;
    change_report?: FileChangeReport;
    recommended_options: string[];
    time_estimates: {[key: string]: number};

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.folder_path = source["folder_path"];
        this.previous_scan = this.convertValues(source["previous_scan"], ScanPass);
        this.change_report = this.convertValues(source["change_report"], FileChangeReport);
        this.recommended_options = source["recommended_options"];
        this.time_estimates = source["time_estimates"];
    }

	convertValues(a: any, classs: any, asMap: boolean = false): any {
	    if (!a) {
	        return a;
	    }
	    if (Array.isArray(a)) {
	        return (a as any[]).map(elem => this.convertValues(elem, classs));
	    } else if ("object" === typeof a) {
	        if (asMap) {
	            for (const key of Object.keys(a)) {
	                a[key] = new classs(a[key]);
	            }
	            return a;
	        }
	        return new classs(a);
	    }
	    return a;
	}
}