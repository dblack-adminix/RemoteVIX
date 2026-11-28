export namespace main {
	
	export class CloudConfig {
	    Provider: string;
	    Endpoint: string;
	    Region: string;
	    User: string;
	    AccessSecret: string;
	    VaultPassword: string;
	    Auto: boolean;
	    Configured: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CloudConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Provider = source["Provider"];
	        this.Endpoint = source["Endpoint"];
	        this.Region = source["Region"];
	        this.User = source["User"];
	        this.AccessSecret = source["AccessSecret"];
	        this.VaultPassword = source["VaultPassword"];
	        this.Auto = source["Auto"];
	        this.Configured = source["Configured"];
	    }
	}
	export class Folder {
	    ID: string;
	    Parent: string;
	    Name: string;
	    Icon: string;
	
	    static createFrom(source: any = {}) {
	        return new Folder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Parent = source["Parent"];
	        this.Name = source["Name"];
	        this.Icon = source["Icon"];
	    }
	}
	export class ImportResult {
	    Added: number;
	    Existing: number;
	    Skipped: number;
	    Folders: number;
	    Passwords: number;
	    WithoutHost: number;
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Added = source["Added"];
	        this.Existing = source["Existing"];
	        this.Skipped = source["Skipped"];
	        this.Folders = source["Folders"];
	        this.Passwords = source["Passwords"];
	        this.WithoutHost = source["WithoutHost"];
	    }
	}
	export class Profile {
	    ID: string;
	    Name: string;
	    Folder: string;
	    Host: string;
	    User: string;
	    Protocol: string;
	    Icon: string;
	    Port: number;
	    Password: string;
	    HasPassword: boolean;
	    ClearPassword: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Folder = source["Folder"];
	        this.Host = source["Host"];
	        this.User = source["User"];
	        this.Protocol = source["Protocol"];
	        this.Icon = source["Icon"];
	        this.Port = source["Port"];
	        this.Password = source["Password"];
	        this.HasPassword = source["HasPassword"];
	        this.ClearPassword = source["ClearPassword"];
	    }
	}
	export class ProgramInfo {
	    Version: string;
	    Website: string;
	
	    static createFrom(source: any = {}) {
	        return new ProgramInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Version = source["Version"];
	        this.Website = source["Website"];
	    }
	}
	export class RDPBounds {
	    X: number;
	    Y: number;
	    Width: number;
	    Height: number;
	    Visible: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RDPBounds(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.X = source["X"];
	        this.Y = source["Y"];
	        this.Width = source["Width"];
	        this.Height = source["Height"];
	        this.Visible = source["Visible"];
	    }
	}
	export class UpdateInfo {
	    Version: string;
	    URL: string;
	    Available: boolean;
	    CanInstall: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Version = source["Version"];
	        this.URL = source["URL"];
	        this.Available = source["Available"];
	        this.CanInstall = source["CanInstall"];
	    }
	}

}

