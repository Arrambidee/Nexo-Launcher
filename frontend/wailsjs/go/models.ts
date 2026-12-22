export namespace auth {
	
	export class Cape {
	    id: string;
	    state: string;
	    url: string;
	    alias: string;
	
	    static createFrom(source: any = {}) {
	        return new Cape(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.state = source["state"];
	        this.url = source["url"];
	        this.alias = source["alias"];
	    }
	}
	export class DeviceCode {
	    userCode: string;
	    verificationUri: string;
	    message: string;
	    expiresIn: number;
	    interval: number;
	
	    static createFrom(source: any = {}) {
	        return new DeviceCode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.userCode = source["userCode"];
	        this.verificationUri = source["verificationUri"];
	        this.message = source["message"];
	        this.expiresIn = source["expiresIn"];
	        this.interval = source["interval"];
	    }
	}
	export class Skin {
	    id: string;
	    state: string;
	    url: string;
	    variant: string;
	
	    static createFrom(source: any = {}) {
	        return new Skin(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.state = source["state"];
	        this.url = source["url"];
	        this.variant = source["variant"];
	    }
	}

}

export namespace config {
	
	export class Config {
	    curseforgeApiKey: string;
	    azureClientId: string;
	    language: string;
	    theme: string;
	    colorBlind: boolean;
	    launchMode: string;
	    memoryMb: number;
	    officialLauncherDir: string;
	    officialLauncherExe: string;
	    devOfflineLaunch?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.curseforgeApiKey = source["curseforgeApiKey"];
	        this.azureClientId = source["azureClientId"];
	        this.language = source["language"];
	        this.theme = source["theme"];
	        this.colorBlind = source["colorBlind"];
	        this.launchMode = source["launchMode"];
	        this.memoryMb = source["memoryMb"];
	        this.officialLauncherDir = source["officialLauncherDir"];
	        this.officialLauncherExe = source["officialLauncherExe"];
	        this.devOfflineLaunch = source["devOfflineLaunch"];
	    }
	}

}

export namespace content {
	
	export class BackupInfo {
	    name: string;
	    // Go type: time
	    created: any;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new BackupInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.created = this.convertValues(source["created"], null);
	        this.size = source["size"];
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
	export class Manual {
	    title: string;
	    url: string;
	    reason: string;
	    fileName?: string;
	    sha1?: string;
	    size?: number;
	    downloadPage?: string;
	    entry?: instance.Content;
	    replaces?: string;
	
	    static createFrom(source: any = {}) {
	        return new Manual(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.url = source["url"];
	        this.reason = source["reason"];
	        this.fileName = source["fileName"];
	        this.sha1 = source["sha1"];
	        this.size = source["size"];
	        this.downloadPage = source["downloadPage"];
	        this.entry = this.convertValues(source["entry"], instance.Content);
	        this.replaces = source["replaces"];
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
	export class Datapack {
	    fileName: string;
	    title: string;
	    author: string;
	    pageUrl: string;
	    iconUrl: string;
	    source: string;
	    projectId: string;
	    versionNumber: string;
	    manual?: Manual;
	
	    static createFrom(source: any = {}) {
	        return new Datapack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.title = source["title"];
	        this.author = source["author"];
	        this.pageUrl = source["pageUrl"];
	        this.iconUrl = source["iconUrl"];
	        this.source = source["source"];
	        this.projectId = source["projectId"];
	        this.versionNumber = source["versionNumber"];
	        this.manual = this.convertValues(source["manual"], Manual);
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
	
	export class Result {
	    installed: instance.Content[];
	    manual: Manual[];
	    skipped: string[];
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.installed = this.convertValues(source["installed"], instance.Content);
	        this.manual = this.convertValues(source["manual"], Manual);
	        this.skipped = source["skipped"];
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
	export class Update {
	    fileName: string;
	    type: string;
	    title: string;
	    source: string;
	    fromVersion: string;
	    toVersion: string;
	    platform: string;
	    projectId: string;
	    versionId: string;
	    pageUrl: string;
	    cross: boolean;
	    allowed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Update(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.type = source["type"];
	        this.title = source["title"];
	        this.source = source["source"];
	        this.fromVersion = source["fromVersion"];
	        this.toVersion = source["toVersion"];
	        this.platform = source["platform"];
	        this.projectId = source["projectId"];
	        this.versionId = source["versionId"];
	        this.pageUrl = source["pageUrl"];
	        this.cross = source["cross"];
	        this.allowed = source["allowed"];
	    }
	}

}

export namespace gamelogs {
	
	export class Chunk {
	    text: string;
	    offset: number;
	    reset: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Chunk(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.offset = source["offset"];
	        this.reset = source["reset"];
	    }
	}
	export class File {
	    name: string;
	    kind: string;
	    size: number;
	    modified: number;
	
	    static createFrom(source: any = {}) {
	        return new File(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.size = source["size"];
	        this.modified = source["modified"];
	    }
	}
	export class Finding {
	    id: string;
	    title: string;
	    detail: string;
	    fix: string;
	    mods?: string[];
	    key?: string;
	    vars?: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Finding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.detail = source["detail"];
	        this.fix = source["fix"];
	        this.mods = source["mods"];
	        this.key = source["key"];
	        this.vars = source["vars"];
	    }
	}

}

export namespace instance {
	
	export class Content {
	    fileName: string;
	    type: string;
	    source: string;
	    projectId?: string;
	    versionId?: string;
	    versionNumber?: string;
	    title: string;
	    author?: string;
	    pageUrl?: string;
	    iconUrl?: string;
	    sha1?: string;
	    enabled: boolean;
	    dependency?: boolean;
	    size?: number;
	    downloadUrl?: string;
	    side?: string;
	
	    static createFrom(source: any = {}) {
	        return new Content(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.type = source["type"];
	        this.source = source["source"];
	        this.projectId = source["projectId"];
	        this.versionId = source["versionId"];
	        this.versionNumber = source["versionNumber"];
	        this.title = source["title"];
	        this.author = source["author"];
	        this.pageUrl = source["pageUrl"];
	        this.iconUrl = source["iconUrl"];
	        this.sha1 = source["sha1"];
	        this.enabled = source["enabled"];
	        this.dependency = source["dependency"];
	        this.size = source["size"];
	        this.downloadUrl = source["downloadUrl"];
	        this.side = source["side"];
	    }
	}
	export class PackInfo {
	    source: string;
	    projectId?: string;
	    versionId?: string;
	    name: string;
	    version?: string;
	
	    static createFrom(source: any = {}) {
	        return new PackInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.projectId = source["projectId"];
	        this.versionId = source["versionId"];
	        this.name = source["name"];
	        this.version = source["version"];
	    }
	}
	export class Instance {
	    id: string;
	    name: string;
	    gameVersion: string;
	    loader: string;
	    loaderVersion?: string;
	    versionId?: string;
	    javaComponent?: string;
	    memoryMb?: number;
	    ready: boolean;
	    // Go type: time
	    created: any;
	    // Go type: time
	    lastPlayed?: any;
	    icon?: string;
	    content: Content[];
	    pack?: PackInfo;
	
	    static createFrom(source: any = {}) {
	        return new Instance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.gameVersion = source["gameVersion"];
	        this.loader = source["loader"];
	        this.loaderVersion = source["loaderVersion"];
	        this.versionId = source["versionId"];
	        this.javaComponent = source["javaComponent"];
	        this.memoryMb = source["memoryMb"];
	        this.ready = source["ready"];
	        this.created = this.convertValues(source["created"], null);
	        this.lastPlayed = this.convertValues(source["lastPlayed"], null);
	        this.icon = source["icon"];
	        this.content = this.convertValues(source["content"], Content);
	        this.pack = this.convertValues(source["pack"], PackInfo);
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

export namespace loader {
	
	export class Version {
	    version: string;
	    stable: boolean;
	    recommended: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Version(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.stable = source["stable"];
	        this.recommended = source["recommended"];
	    }
	}

}

export namespace main {
	
	export class AccountInfo {
	    signedIn: boolean;
	    name: string;
	    uuid: string;
	    skins: auth.Skin[];
	    capes: auth.Cape[];
	    hasClientId: boolean;
	    direct: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.signedIn = source["signedIn"];
	        this.name = source["name"];
	        this.uuid = source["uuid"];
	        this.skins = this.convertValues(source["skins"], auth.Skin);
	        this.capes = this.convertValues(source["capes"], auth.Cape);
	        this.hasClientId = source["hasClientId"];
	        this.direct = source["direct"];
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
	export class AccountSummary {
	    uuid: string;
	    name: string;
	    skinUrl: string;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AccountSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uuid = source["uuid"];
	        this.name = source["name"];
	        this.skinUrl = source["skinUrl"];
	        this.active = source["active"];
	    }
	}
	export class AddFilesResult {
	    added: number;
	    identified: number;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new AddFilesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.added = source["added"];
	        this.identified = source["identified"];
	        this.errors = source["errors"];
	    }
	}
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
	export class CodePreview {
	    kind: string;
	    path: string;
	    pack?: modpack.Pack;
	
	    static createFrom(source: any = {}) {
	        return new CodePreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.path = source["path"];
	        this.pack = this.convertValues(source["pack"], modpack.Pack);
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
	export class InstallRequest {
	    instanceId: string;
	    source: string;
	    projectId: string;
	    versionId: string;
	
	    static createFrom(source: any = {}) {
	        return new InstallRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.instanceId = source["instanceId"];
	        this.source = source["source"];
	        this.projectId = source["projectId"];
	        this.versionId = source["versionId"];
	    }
	}
	export class InstanceConfig {
	    id: string;
	    name: string;
	    gameVersion: string;
	    loader: string;
	    loaderVersion: string;
	    memoryMb: number;
	    essential: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InstanceConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.gameVersion = source["gameVersion"];
	        this.loader = source["loader"];
	        this.loaderVersion = source["loaderVersion"];
	        this.memoryMb = source["memoryMb"];
	        this.essential = source["essential"];
	    }
	}
	export class LauncherStatus {
	    found: boolean;
	    kind: string;
	    path: string;
	    dir: string;
	    running: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LauncherStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.found = source["found"];
	        this.kind = source["kind"];
	        this.path = source["path"];
	        this.dir = source["dir"];
	        this.running = source["running"];
	    }
	}
	export class NewInstance {
	    name: string;
	    gameVersion: string;
	    loader: string;
	    loaderVersion: string;
	    essential: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NewInstance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.gameVersion = source["gameVersion"];
	        this.loader = source["loader"];
	        this.loaderVersion = source["loaderVersion"];
	        this.essential = source["essential"];
	    }
	}
	export class PackRequest {
	    source: string;
	    projectId: string;
	    versionId: string;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new PackRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.projectId = source["projectId"];
	        this.versionId = source["versionId"];
	        this.title = source["title"];
	    }
	}
	export class ShareResult {
	    code: string;
	    count: number;
	    skipped: string[];
	
	    static createFrom(source: any = {}) {
	        return new ShareResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.count = source["count"];
	        this.skipped = source["skipped"];
	    }
	}
	export class SkinEntry {
	    id: string;
	    name: string;
	    variant: string;
	    url: string;
	    added: number;
	    image: string;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SkinEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.variant = source["variant"];
	        this.url = source["url"];
	        this.added = source["added"];
	        this.image = source["image"];
	        this.active = source["active"];
	    }
	}

}

export namespace modpack {
	
	export class ExportResult {
	    path: string;
	    referenced: number;
	    external: number;
	    left: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.referenced = source["referenced"];
	        this.external = source["external"];
	        this.left = source["left"];
	    }
	}
	export class Pack {
	    format: string;
	    name: string;
	    version: string;
	    summary: string;
	    author: string;
	    gameVersion: string;
	    loader: string;
	    loaderVersion: string;
	    modCount: number;
	
	    static createFrom(source: any = {}) {
	        return new Pack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.summary = source["summary"];
	        this.author = source["author"];
	        this.gameVersion = source["gameVersion"];
	        this.loader = source["loader"];
	        this.loaderVersion = source["loaderVersion"];
	        this.modCount = source["modCount"];
	    }
	}

}

export namespace projectpage {
	
	export class Image {
	    url: string;
	    thumb: string;
	    title: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new Image(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.thumb = source["thumb"];
	        this.title = source["title"];
	        this.description = source["description"];
	    }
	}
	export class Link {
	    kind: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new Link(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.url = source["url"];
	    }
	}
	export class Version {
	    id: string;
	    source: string;
	    name: string;
	    number: string;
	    type: string;
	    // Go type: time
	    date: any;
	    gameVersions: string[];
	    loaders: string[];
	    allowed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Version(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.source = source["source"];
	        this.name = source["name"];
	        this.number = source["number"];
	        this.type = source["type"];
	        this.date = this.convertValues(source["date"], null);
	        this.gameVersions = source["gameVersions"];
	        this.loaders = source["loaders"];
	        this.allowed = source["allowed"];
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
	export class Page {
	    markdown: string;
	    html: string;
	    bodySource: string;
	    gallery: Image[];
	    links: Link[];
	    categories: string[];
	    license: string;
	    followers: number;
	    // Go type: time
	    updated: any;
	    clientSide: string;
	    serverSide: string;
	    versions: Version[];
	    modrinthUrl: string;
	    curseforgeUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.markdown = source["markdown"];
	        this.html = source["html"];
	        this.bodySource = source["bodySource"];
	        this.gallery = this.convertValues(source["gallery"], Image);
	        this.links = this.convertValues(source["links"], Link);
	        this.categories = source["categories"];
	        this.license = source["license"];
	        this.followers = source["followers"];
	        this.updated = this.convertValues(source["updated"], null);
	        this.clientSide = source["clientSide"];
	        this.serverSide = source["serverSide"];
	        this.versions = this.convertValues(source["versions"], Version);
	        this.modrinthUrl = source["modrinthUrl"];
	        this.curseforgeUrl = source["curseforgeUrl"];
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

export namespace worlds {
	
	export class Datapack {
	    fileName: string;
	    title: string;
	    author?: string;
	    pageUrl?: string;
	    iconUrl?: string;
	    source: string;
	    projectId?: string;
	    versionNumber?: string;
	
	    static createFrom(source: any = {}) {
	        return new Datapack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.title = source["title"];
	        this.author = source["author"];
	        this.pageUrl = source["pageUrl"];
	        this.iconUrl = source["iconUrl"];
	        this.source = source["source"];
	        this.projectId = source["projectId"];
	        this.versionNumber = source["versionNumber"];
	    }
	}
	export class Server {
	    name: string;
	    address: string;
	    icon?: string;
	
	    static createFrom(source: any = {}) {
	        return new Server(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	        this.icon = source["icon"];
	    }
	}
	export class World {
	    folder: string;
	    name: string;
	    lastPlayed: number;
	    mode: number;
	    hardcore: boolean;
	    version?: string;
	    icon?: string;
	    datapacks: Datapack[];
	
	    static createFrom(source: any = {}) {
	        return new World(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.folder = source["folder"];
	        this.name = source["name"];
	        this.lastPlayed = source["lastPlayed"];
	        this.mode = source["mode"];
	        this.hardcore = source["hardcore"];
	        this.version = source["version"];
	        this.icon = source["icon"];
	        this.datapacks = this.convertValues(source["datapacks"], Datapack);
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

