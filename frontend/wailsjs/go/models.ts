export namespace app {
	
	export class ConfigResponse {
	    concurrent_workers: number;
	    distance_threshold: number;
	    size_threshold: number;
	    // Go type: struct { Host string "json:\"host\""; Port string "json:\"port\""; Database string "json:\"database\""; Options string "json:\"options\"" }
	    psql: any;
	    // Go type: struct { Host string "json:\"host\""; Port string "json:\"port\"" }
	    redis: any;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfigResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.concurrent_workers = source["concurrent_workers"];
	        this.distance_threshold = source["distance_threshold"];
	        this.size_threshold = source["size_threshold"];
	        this.psql = this.convertValues(source["psql"], Object);
	        this.redis = this.convertValues(source["redis"], Object);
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
	    target_hash: string;
	    match_hash: string;
	    target_hashkind: string;
	    match_hashkind: string;
	    target_base64: string;
	    match_base64: string;
	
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
	        this.target_hash = source["target_hash"];
	        this.match_hash = source["match_hash"];
	        this.target_hashkind = source["target_hashkind"];
	        this.match_hashkind = source["match_hashkind"];
	        this.target_base64 = source["target_base64"];
	        this.match_base64 = source["match_base64"];
	    }
	}
	export class ScanPass {
	    id: number;
	    target: string;
	    start_time: string;
	    finished_time: string;
	    files_found: number;
	    images_found: number;
	    potential_matches: number;
	    error_msg: string;
	
	    static createFrom(source: any = {}) {
	        return new ScanPass(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.target = source["target"];
	        this.start_time = source["start_time"];
	        this.finished_time = source["finished_time"];
	        this.files_found = source["files_found"];
	        this.images_found = source["images_found"];
	        this.potential_matches = source["potential_matches"];
	        this.error_msg = source["error_msg"];
	    }
	}

}

