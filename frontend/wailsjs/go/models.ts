export namespace config {
	
	export class DBConfig {
	    name: string;
	    user: string;
	    password: string;
	
	    static createFrom(source: any = {}) {
	        return new DBConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.user = source["user"];
	        this.password = source["password"];
	    }
	}
	export class NginxConfig {
	    port: number;
	
	    static createFrom(source: any = {}) {
	        return new NginxConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	    }
	}
	export class PHPConfig {
	    version: string;
	    memoryLimit: string;
	    maxExecutionTime: number;
	    extensions: string[];
	    port: number;
	
	    static createFrom(source: any = {}) {
	        return new PHPConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.memoryLimit = source["memoryLimit"];
	        this.maxExecutionTime = source["maxExecutionTime"];
	        this.extensions = source["extensions"];
	        this.port = source["port"];
	    }
	}
	export class WordPressConfig {
	    adminUser: string;
	    adminPassword: string;
	    adminEmail: string;
	    siteTitle: string;
	
	    static createFrom(source: any = {}) {
	        return new WordPressConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.adminUser = source["adminUser"];
	        this.adminPassword = source["adminPassword"];
	        this.adminEmail = source["adminEmail"];
	        this.siteTitle = source["siteTitle"];
	    }
	}
	export class ProjectInfo {
	    name: string;
	    type: string;
	    domain: string;
	    https: boolean;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new ProjectInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.domain = source["domain"];
	        this.https = source["https"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class ProjectConfig {
	    project: ProjectInfo;
	    php: PHPConfig;
	    nginx: NginxConfig;
	    database: DBConfig;
	    wordpress: WordPressConfig;
	
	    static createFrom(source: any = {}) {
	        return new ProjectConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = this.convertValues(source["project"], ProjectInfo);
	        this.php = this.convertValues(source["php"], PHPConfig);
	        this.nginx = this.convertValues(source["nginx"], NginxConfig);
	        this.database = this.convertValues(source["database"], DBConfig);
	        this.wordpress = this.convertValues(source["wordpress"], WordPressConfig);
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

export namespace main {
	
	export class ProjectInfo {
	    name: string;
	    type: string;
	    domain: string;
	    phpVersion: string;
	    status: string;
	    nginxPort: number;
	    phpPort: number;
	
	    static createFrom(source: any = {}) {
	        return new ProjectInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.domain = source["domain"];
	        this.phpVersion = source["phpVersion"];
	        this.status = source["status"];
	        this.nginxPort = source["nginxPort"];
	        this.phpPort = source["phpPort"];
	    }
	}
	export class SetupStatus {
	    phpInstalled: boolean;
	    nginxInstalled: boolean;
	    mariadbInstalled: boolean;
	    wpcliInstalled: boolean;
	    cloudflaredInstalled: boolean;
	    mailHogInstalled: boolean;
	    setupComplete: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new SetupStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.phpInstalled = source["phpInstalled"];
	        this.nginxInstalled = source["nginxInstalled"];
	        this.mariadbInstalled = source["mariadbInstalled"];
	        this.wpcliInstalled = source["wpcliInstalled"];
	        this.cloudflaredInstalled = source["cloudflaredInstalled"];
	        this.mailHogInstalled = source["mailHogInstalled"];
	        this.setupComplete = source["setupComplete"];
	        this.message = source["message"];
	    }
	}

}

export namespace ports {
	
	export class PortConflict {
	    Port: number;
	    ServiceName: string;
	    CanDisable: boolean;
	    Message: string;
	
	    static createFrom(source: any = {}) {
	        return new PortConflict(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Port = source["Port"];
	        this.ServiceName = source["ServiceName"];
	        this.CanDisable = source["CanDisable"];
	        this.Message = source["Message"];
	    }
	}

}

export namespace service {
	
	export class ProjectStatus {
	    projectName: string;
	    nginx: string;
	    php: string;
	    mariadb: string;
	    nginxPort: number;
	    phpPort: number;
	
	    static createFrom(source: any = {}) {
	        return new ProjectStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectName = source["projectName"];
	        this.nginx = source["nginx"];
	        this.php = source["php"];
	        this.mariadb = source["mariadb"];
	        this.nginxPort = source["nginxPort"];
	        this.phpPort = source["phpPort"];
	    }
	}

}

export namespace templates {
	
	export class Template {
	    id: string;
	    name: string;
	    description: string;
	    plugins: string[];
	    theme: string;
	    thumbnail: string;
	
	    static createFrom(source: any = {}) {
	        return new Template(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.plugins = source["plugins"];
	        this.theme = source["theme"];
	        this.thumbnail = source["thumbnail"];
	    }
	}

}

