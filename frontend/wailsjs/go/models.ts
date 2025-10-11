export namespace app {
	
	export class ClusterDetails {
	    cluster_id: number;
	    members: models.ImageFile[];
	    recommended_id: number;
	    confidence: number;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new ClusterDetails(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cluster_id = source["cluster_id"];
	        this.members = this.convertValues(source["members"], models.ImageFile);
	        this.recommended_id = source["recommended_id"];
	        this.confidence = source["confidence"];
	        this.status = source["status"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	export class ClusterSummary {
	    cluster_id: number;
	    representative_image_id: number;
	    representative_thumbnail: string;
	    representative_filename: string;
	    representative_filepath: string;
	    size: number;
	    confidence: number;
	    status: string;
	    scan_pass_id: number;
	
	    static createFrom(source: any = {}) {
	        return new ClusterSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cluster_id = source["cluster_id"];
	        this.representative_image_id = source["representative_image_id"];
	        this.representative_thumbnail = source["representative_thumbnail"];
	        this.representative_filename = source["representative_filename"];
	        this.representative_filepath = source["representative_filepath"];
	        this.size = source["size"];
	        this.confidence = source["confidence"];
	        this.status = source["status"];
	        this.scan_pass_id = source["scan_pass_id"];
	    }
	}
	export class RedisConfig {
	    host: string;
	    port: string;
	
	    static createFrom(source: any = {}) {
	        return new RedisConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.port = source["port"];
	    }
	}
	export class PostgresConfig {
	    host: string;
	    port: string;
	    database: string;
	    options: string;
	
	    static createFrom(source: any = {}) {
	        return new PostgresConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.port = source["port"];
	        this.database = source["database"];
	        this.options = source["options"];
	    }
	}
	export class ConfigResponse {
	    concurrent_workers: number;
	    distance_threshold: number;
	    size_threshold: number;
	    psql: PostgresConfig;
	    redis: RedisConfig;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfigResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.concurrent_workers = source["concurrent_workers"];
	        this.distance_threshold = source["distance_threshold"];
	        this.size_threshold = source["size_threshold"];
	        this.psql = this.convertValues(source["psql"], PostgresConfig);
	        this.redis = this.convertValues(source["redis"], RedisConfig);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	
	export class QueueInfo {
	    id: string;
	    display_name: string;
	    description: string;
	    order: number;
	    worker_count: number;
	    is_running: boolean;
	    metrics?: queue.QueueMetrics;
	
	    static createFrom(source: any = {}) {
	        return new QueueInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.display_name = source["display_name"];
	        this.description = source["description"];
	        this.order = source["order"];
	        this.worker_count = source["worker_count"];
	        this.is_running = source["is_running"];
	        this.metrics = this.convertValues(source["metrics"], queue.QueueMetrics);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	
	export class RuntimeConfig {
	    queue_monitoring_enabled: boolean;
	    queue_monitoring_port: number;
	    queue_websocket_url: string;
	    application_instance_id: string;
	    version: string;
	
	    static createFrom(source: any = {}) {
	        return new RuntimeConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.queue_monitoring_enabled = source["queue_monitoring_enabled"];
	        this.queue_monitoring_port = source["queue_monitoring_port"];
	        this.queue_websocket_url = source["queue_websocket_url"];
	        this.application_instance_id = source["application_instance_id"];
	        this.version = source["version"];
	    }
	}

}

export namespace database {
	
	export class ResetOptions {
	    database: boolean;
	    backups: boolean;
	    queue_data: boolean;
	    create_backup: boolean;
	    confirm_delete: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ResetOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.database = source["database"];
	        this.backups = source["backups"];
	        this.queue_data = source["queue_data"];
	        this.create_backup = source["create_backup"];
	        this.confirm_delete = source["confirm_delete"];
	    }
	}

}

export namespace models {
	
	export class AppSettings {
	    id: number;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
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
	    default_flagged_export_path: string;
	    extra_config: number[];
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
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
	        this.default_flagged_export_path = source["default_flagged_export_path"];
	        this.extra_config = source["extra_config"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	export class ChangeSummary {
	    new_count: number;
	    modified_count: number;
	    deleted_count: number;
	    unchanged_count: number;
	    total_files: number;
	
	    static createFrom(source: any = {}) {
	        return new ChangeSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.new_count = source["new_count"];
	        this.modified_count = source["modified_count"];
	        this.deleted_count = source["deleted_count"];
	        this.unchanged_count = source["unchanged_count"];
	        this.total_files = source["total_files"];
	    }
	}
	export class ClassificationConfig {
	    provider: string;
	    api_key?: string;
	    base_url?: string;
	    model?: string;
	    max_retries: number;
	    timeout: number;
	
	    static createFrom(source: any = {}) {
	        return new ClassificationConfig(source);
	    }
	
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
	export class ImageFile {
	    ID: number;
	    // Go type: time
	    CreatedAt: any;
	    // Go type: time
	    UpdatedAt: any;
	    filename: string;
	    file_path: string;
	    thumbnail_base64: string;
	    file_size: number;
	    // Go type: decimal
	    image_hash: any;
	    hash_kind: number;
	    hash_error?: string;
	    // Go type: time
	    modified_at: any;
	    extension: string;
	    scan_pass_id: number;
	    decode_error?: string;
	    exif_error?: string;
	    exif_data: number[];
	    uuid: number[];
	    width?: number;
	    height?: number;
	    // Go type: decimal
	    aspect_ratio?: any;
	    status: string;
	    classification?: string;
	    is_flagged: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImageFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.CreatedAt = this.convertValues(source["CreatedAt"], null);
	        this.UpdatedAt = this.convertValues(source["UpdatedAt"], null);
	        this.filename = source["filename"];
	        this.file_path = source["file_path"];
	        this.thumbnail_base64 = source["thumbnail_base64"];
	        this.file_size = source["file_size"];
	        this.image_hash = this.convertValues(source["image_hash"], null);
	        this.hash_kind = source["hash_kind"];
	        this.hash_error = source["hash_error"];
	        this.modified_at = this.convertValues(source["modified_at"], null);
	        this.extension = source["extension"];
	        this.scan_pass_id = source["scan_pass_id"];
	        this.decode_error = source["decode_error"];
	        this.exif_error = source["exif_error"];
	        this.exif_data = source["exif_data"];
	        this.uuid = source["uuid"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.aspect_ratio = this.convertValues(source["aspect_ratio"], null);
	        this.status = source["status"];
	        this.classification = source["classification"];
	        this.is_flagged = source["is_flagged"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	export class FileInfo {
	    path: string;
	    size: number;
	    // Go type: time
	    modified_at: any;
	    extension: string;
	
	    static createFrom(source: any = {}) {
	        return new FileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.size = source["size"];
	        this.modified_at = this.convertValues(source["modified_at"], null);
	        this.extension = source["extension"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	export class FileChangeReport {
	    new_files: FileInfo[];
	    modified_files: FileInfo[];
	    deleted_files: ImageFile[];
	    unchanged_files: ImageFile[];
	    summary: ChangeSummary;
	
	    static createFrom(source: any = {}) {
	        return new FileChangeReport(source);
	    }
	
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
		    if (a.slice && a.map) {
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
	
	export class FlaggedImage {
	    id: number;
	    image_file_id: number;
	    image_file?: ImageFile;
	    // Go type: time
	    flagged_at: any;
	    notes: string;
	    tags: string;
	    // Go type: time
	    exported_at?: any;
	    export_path: string;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new FlaggedImage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.image_file_id = source["image_file_id"];
	        this.image_file = this.convertValues(source["image_file"], ImageFile);
	        this.flagged_at = this.convertValues(source["flagged_at"], null);
	        this.notes = source["notes"];
	        this.tags = source["tags"];
	        this.exported_at = this.convertValues(source["exported_at"], null);
	        this.export_path = source["export_path"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	export class GetScanImagesResponse {
	    images: ImageFile[];
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new GetScanImagesResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.images = this.convertValues(source["images"], ImageFile);
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	
	    static createFrom(source: any = {}) {
	        return new PotentialMatchDetails(source);
	    }
	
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
	export class ScanOptions {
	    scan_type: string;
	    size_threshold?: number;
	    enable_classification?: boolean;
	    force_reprocess: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ScanOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scan_type = source["scan_type"];
	        this.size_threshold = source["size_threshold"];
	        this.enable_classification = source["enable_classification"];
	        this.force_reprocess = source["force_reprocess"];
	    }
	}
	export class ScanPass {
	    id: number;
	    // Go type: time
	    CreatedAt: any;
	    // Go type: time
	    UpdatedAt: any;
	    target: string;
	    files_found: number;
	    images_found: number;
	    // Go type: time
	    start_time: any;
	    // Go type: time
	    finished_time: any;
	    duration: number;
	    error_msg: string;
	    image_files: ImageFile[];
	    // Go type: time
	    archived_at?: any;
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
	
	    static createFrom(source: any = {}) {
	        return new ScanPass(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.CreatedAt = this.convertValues(source["CreatedAt"], null);
	        this.UpdatedAt = this.convertValues(source["UpdatedAt"], null);
	        this.target = source["target"];
	        this.files_found = source["files_found"];
	        this.images_found = source["images_found"];
	        this.start_time = this.convertValues(source["start_time"], null);
	        this.finished_time = this.convertValues(source["finished_time"], null);
	        this.duration = source["duration"];
	        this.error_msg = source["error_msg"];
	        this.image_files = this.convertValues(source["image_files"], ImageFile);
	        this.archived_at = this.convertValues(source["archived_at"], null);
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
		    if (a.slice && a.map) {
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
	export class ScanPreview {
	    folder_path: string;
	    previous_scan?: ScanPass;
	    change_report?: FileChangeReport;
	    recommended_options: string[];
	    time_estimates: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new ScanPreview(source);
	    }
	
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
		    if (a.slice && a.map) {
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

}

export namespace queue {
	
	export class TaskTypeMetrics {
	    processed: number;
	    succeeded: number;
	    failed: number;
	    average_latency: number;
	    // Go type: time
	    last_processed: any;
	
	    static createFrom(source: any = {}) {
	        return new TaskTypeMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.processed = source["processed"];
	        this.succeeded = source["succeeded"];
	        this.failed = source["failed"];
	        this.average_latency = source["average_latency"];
	        this.last_processed = this.convertValues(source["last_processed"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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
	export class QueueMetrics {
	    pending_count: number;
	    processing_count: number;
	    completed_count: number;
	    failed_count: number;
	    total_processed: number;
	    average_latency: number;
	    // Go type: time
	    last_updated: any;
	    task_type_metrics: Record<string, TaskTypeMetrics>;
	
	    static createFrom(source: any = {}) {
	        return new QueueMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pending_count = source["pending_count"];
	        this.processing_count = source["processing_count"];
	        this.completed_count = source["completed_count"];
	        this.failed_count = source["failed_count"];
	        this.total_processed = source["total_processed"];
	        this.average_latency = source["average_latency"];
	        this.last_updated = this.convertValues(source["last_updated"], null);
	        this.task_type_metrics = this.convertValues(source["task_type_metrics"], TaskTypeMetrics, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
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

}

export namespace services {
	
	export class ExportResult {
	    image_file_id: number;
	    original_path: string;
	    exported_path: string;
	    success: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image_file_id = source["image_file_id"];
	        this.original_path = source["original_path"];
	        this.exported_path = source["exported_path"];
	        this.success = source["success"];
	        this.error = source["error"];
	    }
	}

}

