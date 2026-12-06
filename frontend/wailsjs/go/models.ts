export namespace main {
	
	export class ProcDTO {
	    pid: number;
	    ppid: number;
	    user: string;
	    state: string;
	    ni: number;
	    cpu: number;
	    mem: number;
	    port: number;
	    res: number;
	    cpuTime: number;
	    cmd: string;
	    start: string;
	    threads: number;
	
	    static createFrom(source: any = {}) {
	        return new ProcDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.ppid = source["ppid"];
	        this.user = source["user"];
	        this.state = source["state"];
	        this.ni = source["ni"];
	        this.cpu = source["cpu"];
	        this.mem = source["mem"];
	        this.port = source["port"];
	        this.res = source["res"];
	        this.cpuTime = source["cpuTime"];
	        this.cmd = source["cmd"];
	        this.start = source["start"];
	        this.threads = source["threads"];
	    }
	}
	export class StatsDTO {
	    cpu: number;
	    mem: number;
	    swap: number;
	    load1: number;
	    load5: number;
	    load15: number;
	    uptimeSec: number;
	
	    static createFrom(source: any = {}) {
	        return new StatsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpu = source["cpu"];
	        this.mem = source["mem"];
	        this.swap = source["swap"];
	        this.load1 = source["load1"];
	        this.load5 = source["load5"];
	        this.load15 = source["load15"];
	        this.uptimeSec = source["uptimeSec"];
	    }
	}

}

