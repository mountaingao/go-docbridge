export namespace wails {
	
	export class EngineDTO {
	    code: string;
	    name: string;
	    available: boolean;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new EngineDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.available = source["available"];
	        this.detail = source["detail"];
	    }
	}
	export class SettingsDTO {
	    outputDir: string;
	    assetDir: string;
	
	    static createFrom(source: any = {}) {
	        return new SettingsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.outputDir = source["outputDir"];
	        this.assetDir = source["assetDir"];
	    }
	}
	export class BootstrapDTO {
	    version: string;
	    settings: SettingsDTO;
	    engines: EngineDTO[];
	
	    static createFrom(source: any = {}) {
	        return new BootstrapDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.settings = this.convertValues(source["settings"], SettingsDTO);
	        this.engines = this.convertValues(source["engines"], EngineDTO);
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
	export class ConvertDocumentDTO {
	    inputPath: string;
	
	    static createFrom(source: any = {}) {
	        return new ConvertDocumentDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inputPath = source["inputPath"];
	    }
	}
	export class ConvertImageDTO {
	    inputPath: string;
	    format: string;
	    width: number;
	    height: number;
	    scale: number;
	
	    static createFrom(source: any = {}) {
	        return new ConvertImageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inputPath = source["inputPath"];
	        this.format = source["format"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.scale = source["scale"];
	    }
	}
	export class ConvertMarkdownDTO {
	    markdown: string;
	    format: string;
	    assetDir: string;
	
	    static createFrom(source: any = {}) {
	        return new ConvertMarkdownDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.markdown = source["markdown"];
	        this.format = source["format"];
	        this.assetDir = source["assetDir"];
	    }
	}
	
	export class ImageResultDTO {
	    outputPaths: string[];
	    outputDir: string;
	    format: string;
	    count: number;
	    warnings: string[];
	    errorCode?: string;
	    errorMessage?: string;
	
	    static createFrom(source: any = {}) {
	        return new ImageResultDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.outputPaths = source["outputPaths"];
	        this.outputDir = source["outputDir"];
	        this.format = source["format"];
	        this.count = source["count"];
	        this.warnings = source["warnings"];
	        this.errorCode = source["errorCode"];
	        this.errorMessage = source["errorMessage"];
	    }
	}
	export class PickedFileDTO {
	    path: string;
	    name: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new PickedFileDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.size = source["size"];
	    }
	}
	export class ResultDTO {
	    canceled: boolean;
	    outputPath: string;
	    outputDir: string;
	    format: string;
	    warnings: string[];
	    errorCode?: string;
	    errorMessage?: string;
	
	    static createFrom(source: any = {}) {
	        return new ResultDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.canceled = source["canceled"];
	        this.outputPath = source["outputPath"];
	        this.outputDir = source["outputDir"];
	        this.format = source["format"];
	        this.warnings = source["warnings"];
	        this.errorCode = source["errorCode"];
	        this.errorMessage = source["errorMessage"];
	    }
	}

}

