export namespace main {
	
	export class Result {
	    ok: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	    }
	}
	export class State {
	    clientVersion: string;
	    clientLatest: string;
	    clientUpdateAvail: boolean;
	    serverURL: string;
	    loggedIn: boolean;
	    userName: string;
	    betaAllowed: boolean;
	    connected: boolean;
	    wowPath: string;
	    wowPathValid: boolean;
	    addonsDir: string;
	    addonInstalled: string;
	    addonLatest: string;
	    addonUpdateAvail: boolean;
	    changelog: string;
	    shareLogs: boolean;
	    savedVarsFound: boolean;
	    savedVarsModified: string;
	    lastLogUpload: string;
	    uploadCount: number;
	    runsShared: number;
	    statusMessage: string;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.clientVersion = source["clientVersion"];
	        this.clientLatest = source["clientLatest"];
	        this.clientUpdateAvail = source["clientUpdateAvail"];
	        this.serverURL = source["serverURL"];
	        this.loggedIn = source["loggedIn"];
	        this.userName = source["userName"];
	        this.betaAllowed = source["betaAllowed"];
	        this.connected = source["connected"];
	        this.wowPath = source["wowPath"];
	        this.wowPathValid = source["wowPathValid"];
	        this.addonsDir = source["addonsDir"];
	        this.addonInstalled = source["addonInstalled"];
	        this.addonLatest = source["addonLatest"];
	        this.addonUpdateAvail = source["addonUpdateAvail"];
	        this.changelog = source["changelog"];
	        this.shareLogs = source["shareLogs"];
	        this.savedVarsFound = source["savedVarsFound"];
	        this.savedVarsModified = source["savedVarsModified"];
	        this.lastLogUpload = source["lastLogUpload"];
	        this.uploadCount = source["uploadCount"];
	        this.runsShared = source["runsShared"];
	        this.statusMessage = source["statusMessage"];
	    }
	}

}

