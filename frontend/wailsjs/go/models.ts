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
	export class GameVersion {
	    id: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new GameVersion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	    }
	}

}

export namespace search {
	
	export class Query {
	    text: string;
	    projectType: string;
	    gameVersion: string;
	    loader: string;
	    page: number;
	
	    static createFrom(source: any = {}) {
	        return new Query(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.projectType = source["projectType"];
	        this.gameVersion = source["gameVersion"];
	        this.loader = source["loader"];
	        this.page = source["page"];
	    }
	}
	export class SourceRef {
	    id: string;
	    slug: string;
	    url: string;
	    author: string;
	    downloads: number;
	    distributionAllowed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SourceRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.slug = source["slug"];
	        this.url = source["url"];
	        this.author = source["author"];
	        this.downloads = source["downloads"];
	        this.distributionAllowed = source["distributionAllowed"];
	    }
	}
	export class Result {
	    key: string;
	    title: string;
	    summary: string;
	    author: string;
	    iconUrl: string;
	    downloads: number;
	    projectType: string;
	    source: string;
	    modrinth?: SourceRef;
	    curseforge?: SourceRef;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.author = source["author"];
	        this.iconUrl = source["iconUrl"];
	        this.downloads = source["downloads"];
	        this.projectType = source["projectType"];
	        this.source = source["source"];
	        this.modrinth = this.convertValues(source["modrinth"], SourceRef);
	        this.curseforge = this.convertValues(source["curseforge"], SourceRef);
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
	export class Response {
	    results: Result[];
	    modrinthError?: string;
	    curseforgeError?: string;
	    curseforgeOff: boolean;
	    hasMore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Response(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.results = this.convertValues(source["results"], Result);
	        this.modrinthError = source["modrinthError"];
	        this.curseforgeError = source["curseforgeError"];
	        this.curseforgeOff = source["curseforgeOff"];
	        this.hasMore = source["hasMore"];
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

