export namespace main {
	
	export class Task {
	    id: string;
	    text: string;
	    completed: boolean;
	    priority: number;
	    createdAt: string;
	    completedAt?: string;
	    dueDate?: string;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	        this.completed = source["completed"];
	        this.priority = source["priority"];
	        this.createdAt = source["createdAt"];
	        this.completedAt = source["completedAt"];
	        this.dueDate = source["dueDate"];
	    }
	}
	export class AllData {
	    tasks: Task[];
	    settings: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new AllData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tasks = this.convertValues(source["tasks"], Task);
	        this.settings = source["settings"];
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

