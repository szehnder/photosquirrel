
export class PotentialMatchDetails2 {
	constructor(data?: any) {
		if (data) {
		
			
			this.targetID = data.targetID;
			
		
			
			this.matchID = data.matchID;
			
		
			
			this.targetFilename = data.targetFilename;
			
		
			
			this.matchFilename = data.matchFilename;
			
		
			
			this.targetFilepath = data.targetFilepath;
			
		
			
			this.matchFilepath = data.matchFilepath;
			
		
			
			this.targetFilesize = data.targetFilesize;
			
		
			
			this.matchFilesize = data.matchFilesize;
			
		
			
			this.targetExtension = data.targetExtension;
			
		
			
			this.matchExtension = data.matchExtension;
			
		
			
			this.targetScanPassID = data.targetScanPassID;
			
		
			
			this.matchScanPassID = data.matchScanPassID;
			
		
			
			this.targetExifData = data.targetExifData;
			
		
			
			this.matchExifData = data.matchExifData;
			
		
			
			this.targetHash = data.targetHash;
			
		
			
			this.matchHash = data.matchHash;
			
		
			
			this.targetHashkind = data.targetHashkind;
			
		
			
			this.matchHashkind = data.matchHashkind;
			
		
			
			this.targetBase64 = data.targetBase64;
			
		
			
			this.matchBase64 = data.matchBase64;
			
		
		}
	}

		targetID: number = numberDefault;

		matchID: number = numberDefault;

		targetFilename: string = stringDefault;

		matchFilename: string = stringDefault;

		targetFilepath: string = stringDefault;

		matchFilepath: string = stringDefault;

		targetFilesize: number = numberDefault;

		matchFilesize: number = numberDefault;

		targetExtension: string = stringDefault;

		matchExtension: string = stringDefault;

		targetScanPassID: number = numberDefault;

		matchScanPassID: number = numberDefault;

		targetExifData: JSON = JSONDefault;

		matchExifData: JSON = JSONDefault;

		targetHash: string = stringDefault;

		matchHash: string = stringDefault;

		targetHashkind: string = stringDefault;

		matchHashkind: string = stringDefault;

		targetBase64: string = stringDefault;

		matchBase64: string = stringDefault;

}


// these defaults make the template easier to write.
const stringDefault = ''
const numberDefault = 0
const booleanDefault = false
const anyDefault = null
const JSONDefault = null