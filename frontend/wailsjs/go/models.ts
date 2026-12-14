export namespace config {
	
	export class Config {
	    curseforgeApiKey: string;
	    azureClientId: string;
	    language: string;
	    launchMode: string;
	    memoryMb: number;
	    officialLauncherDir: string;
	    devOfflineLaunch?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.curseforgeApiKey = source["curseforgeApiKey"];
	        this.azureClientId = source["azureClientId"];
	        this.language = source["language"];
	        this.launchMode = source["launchMode"];
	        this.memoryMb = source["memoryMb"];
	        this.officialLauncherDir = source["officialLauncherDir"];
	        this.devOfflineLaunch = source["devOfflineLaunch"];
	    }
	}

}

export namespace main {
	
	export class AppInfo {
	    version: string;
	    dataDir: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.dataDir = source["dataDir"];
	    }
	}

}

