/* Do not change, this code is generated from Golang structs */


export class Decimal {


    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);

    }
}
export class Time {


    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);

    }
}
export class ImageFile {
    ID: number;
    CreatedAt: Time;
    UpdatedAt: Time;
    filename: string;
    file_path: string;
    thumbnail: number[];
    file_size: number;
    image_hash: Decimal;
    hash_kind: number;
    hash_error?: string;
    modified_at: Time;
    extension: string;
    scan_pass_id: number;
    decode_error?: string;
    exif_error?: string;
    exif_data: number[];
    uuid: number[];
    width?: number;
    height?: number;
    aspect_ratio?: Decimal;
    status: string;
    classification?: string;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.ID = source["ID"];
        this.CreatedAt = this.convertValues(source["CreatedAt"], Time);
        this.UpdatedAt = this.convertValues(source["UpdatedAt"], Time);
        this.filename = source["filename"];
        this.file_path = source["file_path"];
        this.thumbnail = source["thumbnail"];
        this.file_size = source["file_size"];
        this.image_hash = this.convertValues(source["image_hash"], Decimal);
        this.hash_kind = source["hash_kind"];
        this.hash_error = source["hash_error"];
        this.modified_at = this.convertValues(source["modified_at"], Time);
        this.extension = source["extension"];
        this.scan_pass_id = source["scan_pass_id"];
        this.decode_error = source["decode_error"];
        this.exif_error = source["exif_error"];
        this.exif_data = source["exif_data"];
        this.uuid = source["uuid"];
        this.width = source["width"];
        this.height = source["height"];
        this.aspect_ratio = this.convertValues(source["aspect_ratio"], Decimal);
        this.status = source["status"];
        this.classification = source["classification"];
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
export class PotentialMatch {
    ID: number;
    CreatedAt: Time;
    UpdatedAt: Time;
    target: number;
    match: number;
    confidence: number;
    match_details: number[];
    ignored_at: number;
    archived_at?: Time;
    selected_image_id?: number;
    moved_image_id?: number;
    decision_type?: string;
    decision_made_at?: Time;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.ID = source["ID"];
        this.CreatedAt = this.convertValues(source["CreatedAt"], Time);
        this.UpdatedAt = this.convertValues(source["UpdatedAt"], Time);
        this.target = source["target"];
        this.match = source["match"];
        this.confidence = source["confidence"];
        this.match_details = source["match_details"];
        this.ignored_at = source["ignored_at"];
        this.archived_at = this.convertValues(source["archived_at"], Time);
        this.selected_image_id = source["selected_image_id"];
        this.moved_image_id = source["moved_image_id"];
        this.decision_type = source["decision_type"];
        this.decision_made_at = this.convertValues(source["decision_made_at"], Time);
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
export class ScanPass {
    id: number;
    CreatedAt: Time;
    UpdatedAt: Time;
    target: string;
    files_found: number;
    images_found: number;
    start_time: Time;
    finished_time: Time;
    duration: number;
    error_msg: string;
    image_files: ImageFile[];
    archived_at?: Time;
    size_threshold: number;
    distance_threshold: number;
    concurrent_workers: number;
    potential_matches: number;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.id = source["id"];
        this.CreatedAt = this.convertValues(source["CreatedAt"], Time);
        this.UpdatedAt = this.convertValues(source["UpdatedAt"], Time);
        this.target = source["target"];
        this.files_found = source["files_found"];
        this.images_found = source["images_found"];
        this.start_time = this.convertValues(source["start_time"], Time);
        this.finished_time = this.convertValues(source["finished_time"], Time);
        this.duration = source["duration"];
        this.error_msg = source["error_msg"];
        this.image_files = this.convertValues(source["image_files"], ImageFile);
        this.archived_at = this.convertValues(source["archived_at"], Time);
        this.size_threshold = source["size_threshold"];
        this.distance_threshold = source["distance_threshold"];
        this.concurrent_workers = source["concurrent_workers"];
        this.potential_matches = source["potential_matches"];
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