export namespace background {
	
	export class Background {
	    image: string;
	    opacity: number;
	    blur: number;
	    brightness: number;
	    contrast: number;
	    saturation: number;
	    smoke: number;
	    smokeColor: string;
	    smokeStyle: string;
	    fit: string;
	    tile: number;
	    imageData?: string;
	
	    static createFrom(source: any = {}) {
	        return new Background(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image = source["image"];
	        this.opacity = source["opacity"];
	        this.blur = source["blur"];
	        this.brightness = source["brightness"];
	        this.contrast = source["contrast"];
	        this.saturation = source["saturation"];
	        this.smoke = source["smoke"];
	        this.smokeColor = source["smokeColor"];
	        this.smokeStyle = source["smokeStyle"];
	        this.fit = source["fit"];
	        this.tile = source["tile"];
	        this.imageData = source["imageData"];
	    }
	}

}

export namespace connection {
	
	export class Config {
	    protocol: string;
	    host: string;
	    port: number;
	    user: string;
	    password: string;
	    encryption: string;
	    authType: string;
	    sshKeyPath: string;
	    timeoutSec: number;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.protocol = source["protocol"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.user = source["user"];
	        this.password = source["password"];
	        this.encryption = source["encryption"];
	        this.authType = source["authType"];
	        this.sshKeyPath = source["sshKeyPath"];
	        this.timeoutSec = source["timeoutSec"];
	    }
	}
	export class ConnInfo {
	    id: string;
	    name: string;
	    host: string;
	    protocol: string;
	    port: number;
	    user: string;
	    siteId?: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.protocol = source["protocol"];
	        this.port = source["port"];
	        this.user = source["user"];
	        this.siteId = source["siteId"];
	    }
	}
	export class RemoteFileEntry {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size: number;
	    // Go type: time
	    modTime: any;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new RemoteFileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.modTime = this.convertValues(source["modTime"], null);
	        this.mode = source["mode"];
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

export namespace favorites {
	
	export class Favorite {
	    path: string;
	    isDir: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Favorite(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	    }
	}

}

export namespace fs {
	
	export class FileEntry {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size: number;
	    // Go type: time
	    modTime: any;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.modTime = this.convertValues(source["modTime"], null);
	        this.mode = source["mode"];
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
	export class Place {
	    kind: string;
	    path: string;
	    name?: string;
	
	    static createFrom(source: any = {}) {
	        return new Place(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.path = source["path"];
	        this.name = source["name"];
	    }
	}

}

export namespace main {
	
	export class BackgroundFile {
	    name: string;
	    dataUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new BackgroundFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.dataUrl = source["dataUrl"];
	    }
	}
	export class CustomSoundFile {
	    path: string;
	    name: string;
	    dataUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new CustomSoundFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.dataUrl = source["dataUrl"];
	    }
	}
	export class DirSizeResult {
	    size: number;
	    files: number;
	    partial: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DirSizeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.size = source["size"];
	        this.files = source["files"];
	        this.partial = source["partial"];
	    }
	}
	export class ImportEntry {
	    index: number;
	    name: string;
	    protocol: string;
	    host: string;
	    port: number;
	    user: string;
	    folder: string;
	    authType: string;
	    duplicate: boolean;
	    sameAs: string;
	    noPassword: boolean;
	    unsupported: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.name = source["name"];
	        this.protocol = source["protocol"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.user = source["user"];
	        this.folder = source["folder"];
	        this.authType = source["authType"];
	        this.duplicate = source["duplicate"];
	        this.sameAs = source["sameAs"];
	        this.noPassword = source["noPassword"];
	        this.unsupported = source["unsupported"];
	    }
	}
	export class ImportFileInfo {
	    path: string;
	    needsPassphrase: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportFileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.needsPassphrase = source["needsPassphrase"];
	    }
	}
	export class ImportPreview {
	    format: string;
	    entries: ImportEntry[];
	
	    static createFrom(source: any = {}) {
	        return new ImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.entries = this.convertValues(source["entries"], ImportEntry);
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
	export class OpenResult {
	    id: string;
	    path: string;
	    noDefaultApp: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OpenResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.path = source["path"];
	        this.noDefaultApp = source["noDefaultApp"];
	    }
	}
	export class Preview {
	    kind: string;
	    data: string;
	    size: number;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Preview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.data = source["data"];
	        this.size = source["size"];
	        this.truncated = source["truncated"];
	    }
	}
	export class RemoteSearchResult {
	    entries: connection.RemoteFileEntry[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RemoteSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entries = this.convertValues(source["entries"], connection.RemoteFileEntry);
	        this.truncated = source["truncated"];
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
	export class SearchIndexInfo {
	    dir: string;
	    sizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchIndexInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.sizeBytes = source["sizeBytes"];
	    }
	}
	export class SecurityStatus {
	    enabled: boolean;
	    locked: boolean;
	    keyringAvailable: boolean;
	    minLength: number;
	
	    static createFrom(source: any = {}) {
	        return new SecurityStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.locked = source["locked"];
	        this.keyringAvailable = source["keyringAvailable"];
	        this.minLength = source["minLength"];
	    }
	}
	export class UpdateInfo {
	    current: string;
	    latest: string;
	    available: boolean;
	    releaseUrl: string;
	    kind: string;
	    downloadUrl: string;
	    downloadName: string;
	    command: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.available = source["available"];
	        this.releaseUrl = source["releaseUrl"];
	        this.kind = source["kind"];
	        this.downloadUrl = source["downloadUrl"];
	        this.downloadName = source["downloadName"];
	        this.command = source["command"];
	    }
	}

}

export namespace settings {
	
	export class Settings {
	    theme: string;
	    language: string;
	    maxConcurrentTransfers: number;
	    defaultLocalDir: string;
	    defaultPort: number;
	    connectionTimeoutSec: number;
	    showHiddenFiles: boolean;
	    confirmOnDelete: boolean;
	    dateFormat: string;
	    maxTransferSpeedKBps: number;
	    accentColor: string;
	    accentGradient: boolean;
	    accentColor2: string;
	    accentGradientAngle: number;
	    maxConnections: number;
	    connectCardShadow: boolean;
	    animations: boolean;
	    windowWidth: number;
	    windowHeight: number;
	    startMaximized: boolean;
	    showWindowSizeBadge: boolean;
	    closeSiteManagerOnClickOutside: boolean;
	    doubleClickNavigateUp: boolean;
	    notificationSoundEnabled: boolean;
	    notificationSound: string;
	    notificationVolume: number;
	    notificationMuted: boolean;
	    queueDoneBubble: boolean;
	    queueDoneCommand: string;
	    customSoundName: string;
	    customSoundStart: number;
	    customSoundEnd: number;
	    searchIndexEnabled: boolean;
	    searchIndexAsked: boolean;
	    onboardingDone: boolean;
	    checkUpdates: boolean;
	    skippedUpdateVersion: string;
	    syncCreateMissing: boolean;
	    compareBy: string;
	    compareHideIdentical: boolean;
	    compareAlign: boolean;
	    caseSensitiveSort: boolean;
	    autoLockValue: number;
	    autoLockUnit: string;
	    holdToDelete: boolean;
	    holdToDeleteSeconds: number;
	    previewSpaceMode: string;
	    background: background.Background;
	    backgroundCardOpacity: number;
	    backgroundConnectedOn: boolean;
	    backgroundConnected: background.Background;
	    backgroundScope?: string;
	    backgroundPanelOpacity: number;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.language = source["language"];
	        this.maxConcurrentTransfers = source["maxConcurrentTransfers"];
	        this.defaultLocalDir = source["defaultLocalDir"];
	        this.defaultPort = source["defaultPort"];
	        this.connectionTimeoutSec = source["connectionTimeoutSec"];
	        this.showHiddenFiles = source["showHiddenFiles"];
	        this.confirmOnDelete = source["confirmOnDelete"];
	        this.dateFormat = source["dateFormat"];
	        this.maxTransferSpeedKBps = source["maxTransferSpeedKBps"];
	        this.accentColor = source["accentColor"];
	        this.accentGradient = source["accentGradient"];
	        this.accentColor2 = source["accentColor2"];
	        this.accentGradientAngle = source["accentGradientAngle"];
	        this.maxConnections = source["maxConnections"];
	        this.connectCardShadow = source["connectCardShadow"];
	        this.animations = source["animations"];
	        this.windowWidth = source["windowWidth"];
	        this.windowHeight = source["windowHeight"];
	        this.startMaximized = source["startMaximized"];
	        this.showWindowSizeBadge = source["showWindowSizeBadge"];
	        this.closeSiteManagerOnClickOutside = source["closeSiteManagerOnClickOutside"];
	        this.doubleClickNavigateUp = source["doubleClickNavigateUp"];
	        this.notificationSoundEnabled = source["notificationSoundEnabled"];
	        this.notificationSound = source["notificationSound"];
	        this.notificationVolume = source["notificationVolume"];
	        this.notificationMuted = source["notificationMuted"];
	        this.queueDoneBubble = source["queueDoneBubble"];
	        this.queueDoneCommand = source["queueDoneCommand"];
	        this.customSoundName = source["customSoundName"];
	        this.customSoundStart = source["customSoundStart"];
	        this.customSoundEnd = source["customSoundEnd"];
	        this.searchIndexEnabled = source["searchIndexEnabled"];
	        this.searchIndexAsked = source["searchIndexAsked"];
	        this.onboardingDone = source["onboardingDone"];
	        this.checkUpdates = source["checkUpdates"];
	        this.skippedUpdateVersion = source["skippedUpdateVersion"];
	        this.syncCreateMissing = source["syncCreateMissing"];
	        this.compareBy = source["compareBy"];
	        this.compareHideIdentical = source["compareHideIdentical"];
	        this.compareAlign = source["compareAlign"];
	        this.caseSensitiveSort = source["caseSensitiveSort"];
	        this.autoLockValue = source["autoLockValue"];
	        this.autoLockUnit = source["autoLockUnit"];
	        this.holdToDelete = source["holdToDelete"];
	        this.holdToDeleteSeconds = source["holdToDeleteSeconds"];
	        this.previewSpaceMode = source["previewSpaceMode"];
	        this.background = this.convertValues(source["background"], background.Background);
	        this.backgroundCardOpacity = source["backgroundCardOpacity"];
	        this.backgroundConnectedOn = source["backgroundConnectedOn"];
	        this.backgroundConnected = this.convertValues(source["backgroundConnected"], background.Background);
	        this.backgroundScope = source["backgroundScope"];
	        this.backgroundPanelOpacity = source["backgroundPanelOpacity"];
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

export namespace sites {
	
	export class Site {
	    id: string;
	    name: string;
	    protocol: string;
	    host: string;
	    port: number;
	    encryption: string;
	    authType: string;
	    user: string;
	    password: string;
	    sshKeyPath: string;
	    remoteDir: string;
	    note: string;
	    folder?: string;
	    bgMode?: string;
	    bg?: background.Background;
	
	    static createFrom(source: any = {}) {
	        return new Site(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.protocol = source["protocol"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.encryption = source["encryption"];
	        this.authType = source["authType"];
	        this.user = source["user"];
	        this.password = source["password"];
	        this.sshKeyPath = source["sshKeyPath"];
	        this.remoteDir = source["remoteDir"];
	        this.note = source["note"];
	        this.folder = source["folder"];
	        this.bgMode = source["bgMode"];
	        this.bg = this.convertValues(source["bg"], background.Background);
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

export namespace transfer {
	
	export class Job {
	    id: string;
	    direction: string;
	    localPath: string;
	    remotePath: string;
	    remoteHost: string;
	    connId: string;
	    account: string;
	    name: string;
	    size: number;
	    bytesDone: number;
	    status: string;
	    error: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    finishedAt: any;
	    // Go type: time
	    srcModTime: any;
	    resume: boolean;
	    wrote: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Job(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.direction = source["direction"];
	        this.localPath = source["localPath"];
	        this.remotePath = source["remotePath"];
	        this.remoteHost = source["remoteHost"];
	        this.connId = source["connId"];
	        this.account = source["account"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.bytesDone = source["bytesDone"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.finishedAt = this.convertValues(source["finishedAt"], null);
	        this.srcModTime = this.convertValues(source["srcModTime"], null);
	        this.resume = source["resume"];
	        this.wrote = source["wrote"];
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

