import { mkdir, open, readFile, rename, unlink } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { randomUUID } from "node:crypto";

const fileOperations = new Map();

async function serialize(operations, key, run) {
  const previous = operations.get(key) ?? Promise.resolve();
  const current = previous.catch(() => {}).then(run);
  operations.set(key, current);
  try {
    return await current;
  } finally {
    if (operations.get(key) === current) operations.delete(key);
  }
}

export class MemoryRuntimeStateStore420 {
  constructor(seed=[]) {
    this.jobs = new Map(seed.map((x) => [x.jobId, structuredClone(x)]));
    this.operations = new Map();
  }
  async get(jobId){return this.jobs.has(jobId)?structuredClone(this.jobs.get(jobId)):null;}
  async put(state){this.jobs.set(state.jobId,structuredClone(state));return structuredClone(state);}
  async list(){return [...this.jobs.values()].map((value)=>structuredClone(value));}
  withJob(jobId, run) { return serialize(this.operations, jobId, run); }
}

// One provider process owns a state file. Instances in that process serialize
// writes and work on the same job, including when restoring a runtime instance.
export class FileRuntimeStateStore420 {
  constructor(path) {
    if (!path) throw new TypeError("state path required");
    this.path = resolve(path);
  }

  async _read() {
    try {
      const doc = JSON.parse(await readFile(this.path, "utf8"));
      if (doc?.version !== 1 || !doc.jobs || typeof doc.jobs !== "object" || Array.isArray(doc.jobs)) {
        throw new Error("invalid provider state file");
      }
      return doc;
    } catch (error) {
      if (error?.code === "ENOENT") return {version:1,jobs:{}};
      throw error;
    }
  }

  async _write(doc) {
    const directory = dirname(this.path);
    await mkdir(directory, {recursive:true});
    const tmp = this.path + "." + randomUUID() + ".tmp";
    try {
      const file = await open(tmp, "wx", 0o600);
      try {
        await file.writeFile(JSON.stringify(doc));
        await file.sync();
      } finally {
        await file.close();
      }
      await rename(tmp, this.path);
      if (process.platform !== "win32") {
        const dir = await open(directory, "r");
        try { await dir.sync(); } finally { await dir.close(); }
      }
    } finally {
      await unlink(tmp).catch((error) => {
        if (error.code !== "ENOENT") throw error;
      });
    }
  }

  async get(jobId) {
    const doc = await this._read();
    return Object.hasOwn(doc.jobs, jobId) ? doc.jobs[jobId] : null;
  }

  put(state) {
    const saved = structuredClone(state);
    return serialize(fileOperations, this.path, async () => {
      const doc = await this._read();
      doc.jobs = {...doc.jobs, [saved.jobId]:saved};
      await this._write(doc);
      return structuredClone(saved);
    });
  }

  async list() {
    return Object.values((await this._read()).jobs);
  }

  withJob(jobId, run) {
    return serialize(fileOperations, JSON.stringify([this.path, jobId]), run);
  }
}
