/* Do not change, this code is generated from Golang structs */


export class Decimal {


    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);

    }
}
export class DeletedAt {
    Time: Time;
    Valid: boolean;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.Time = this.convertValues(source["Time"], Time);
        this.Valid = source["Valid"];
    }

	convertValues(a: any, classs: any, asMap: boolean = false): any {
	    if (!a) {
	        return a;
	    }
	    if (a.slice) {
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
export class Time {


    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);

    }
}
export class ImageFile {
    ID: number;
    CreatedAt: Time;
    UpdatedAt: Time;
    DeletedAt: DeletedAt;
    filename: string;
    FilePath: string;
    Thumbnail: number[];
    FileSize: number;
    ImageHash: Decimal;
    HashKind: number;
    HashError: string;
    ModifiedAt: Time;
    Extension: string;
    ScanPassID: number;
    DecodeError: string;
    ExifError: string;
    ExifData: number[];
    UUID: number[];

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.ID = source["ID"];
        this.CreatedAt = this.convertValues(source["CreatedAt"], Time);
        this.UpdatedAt = this.convertValues(source["UpdatedAt"], Time);
        this.DeletedAt = this.convertValues(source["DeletedAt"], DeletedAt);
        this.filename = source["filename"];
        this.FilePath = source["FilePath"];
        this.Thumbnail = source["Thumbnail"];
        this.FileSize = source["FileSize"];
        this.ImageHash = this.convertValues(source["ImageHash"], Decimal);
        this.HashKind = source["HashKind"];
        this.HashError = source["HashError"];
        this.ModifiedAt = this.convertValues(source["ModifiedAt"], Time);
        this.Extension = source["Extension"];
        this.ScanPassID = source["ScanPassID"];
        this.DecodeError = source["DecodeError"];
        this.ExifError = source["ExifError"];
        this.ExifData = source["ExifData"];
        this.UUID = source["UUID"];
    }

	convertValues(a: any, classs: any, asMap: boolean = false): any {
	    if (!a) {
	        return a;
	    }
	    if (a.slice) {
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
    DeletedAt: DeletedAt;
    Target: number;
    Match: number;
    Confidence: number;
    MatchDetails: number[];
    IgnoredAt: Time;
    ArchivedAt: Time;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.ID = source["ID"];
        this.CreatedAt = this.convertValues(source["CreatedAt"], Time);
        this.UpdatedAt = this.convertValues(source["UpdatedAt"], Time);
        this.DeletedAt = this.convertValues(source["DeletedAt"], DeletedAt);
        this.Target = source["Target"];
        this.Match = source["Match"];
        this.Confidence = source["Confidence"];
        this.MatchDetails = source["MatchDetails"];
        this.IgnoredAt = this.convertValues(source["IgnoredAt"], Time);
        this.ArchivedAt = this.convertValues(source["ArchivedAt"], Time);
    }

	convertValues(a: any, classs: any, asMap: boolean = false): any {
	    if (!a) {
	        return a;
	    }
	    if (a.slice) {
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
    ID: number;
    CreatedAt: Time;
    UpdatedAt: Time;
    DeletedAt: DeletedAt;
    Target: string;
    FilesFound: number;
    ImagesFound: number;
    StartTime: Time;
    FinishedTime: Time;
    Duration: number;
    ErrorMsg: string;
    ImageFiles: ImageFile[];
    ArchivedAt: Time;
    SizeThreshold: number;
    DistanceThreshold: number;
    ConcurrentWorkers: number;
    PotentialMatches: number;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.ID = source["ID"];
        this.CreatedAt = this.convertValues(source["CreatedAt"], Time);
        this.UpdatedAt = this.convertValues(source["UpdatedAt"], Time);
        this.DeletedAt = this.convertValues(source["DeletedAt"], DeletedAt);
        this.Target = source["Target"];
        this.FilesFound = source["FilesFound"];
        this.ImagesFound = source["ImagesFound"];
        this.StartTime = this.convertValues(source["StartTime"], Time);
        this.FinishedTime = this.convertValues(source["FinishedTime"], Time);
        this.Duration = source["Duration"];
        this.ErrorMsg = source["ErrorMsg"];
        this.ImageFiles = this.convertValues(source["ImageFiles"], ImageFile);
        this.ArchivedAt = this.convertValues(source["ArchivedAt"], Time);
        this.SizeThreshold = source["SizeThreshold"];
        this.DistanceThreshold = source["DistanceThreshold"];
        this.ConcurrentWorkers = source["ConcurrentWorkers"];
        this.PotentialMatches = source["PotentialMatches"];
    }

	convertValues(a: any, classs: any, asMap: boolean = false): any {
	    if (!a) {
	        return a;
	    }
	    if (a.slice) {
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
    TargetID: number;
    MatchID: number;
    TargetFilename: string;
    MatchFilename: string;
    TargetFilepath: string;
    MatchFilepath: string;
    TargetFilesize: number;
    MatchFilesize: number;
    TargetExtension: string;
    MatchExtension: string;
    TargetScanPassId: number;
    MatchScanPassId: number;
    TargetExifData: number[];
    MatchExifData: number[];
    TargetHash: string;
    MatchHash: string;
    TargetHashkind: string;
    MatchHashkind: string;
    TargetBase64: string;
    MatchBase64: string;

    constructor(source: any = {}) {
        if ('string' === typeof source) source = JSON.parse(source);
        this.TargetID = source["TargetID"];
        this.MatchID = source["MatchID"];
        this.TargetFilename = source["TargetFilename"];
        this.MatchFilename = source["MatchFilename"];
        this.TargetFilepath = source["TargetFilepath"];
        this.MatchFilepath = source["MatchFilepath"];
        this.TargetFilesize = source["TargetFilesize"];
        this.MatchFilesize = source["MatchFilesize"];
        this.TargetExtension = source["TargetExtension"];
        this.MatchExtension = source["MatchExtension"];
        this.TargetScanPassId = source["TargetScanPassId"];
        this.MatchScanPassId = source["MatchScanPassId"];
        this.TargetExifData = source["TargetExifData"];
        this.MatchExifData = source["MatchExifData"];
        this.TargetHash = source["TargetHash"];
        this.MatchHash = source["MatchHash"];
        this.TargetHashkind = source["TargetHashkind"];
        this.MatchHashkind = source["MatchHashkind"];
        this.TargetBase64 = source["TargetBase64"];
        this.MatchBase64 = source["MatchBase64"];
    }
}