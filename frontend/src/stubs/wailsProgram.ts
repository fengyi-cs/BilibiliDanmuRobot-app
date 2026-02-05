// Web-mode stub for Wails bindings.

function notAvailable(fn: string): never {
  throw new Error(`Wails binding '${fn}' is not available in web mode`);
}

export async function Monitor(): Promise<any> {
  return notAvailable("Monitor");
}

export async function Start(): Promise<any> {
  return notAvailable("Start");
}

export async function Stop(): Promise<any> {
  return notAvailable("Stop");
}

export async function Restart(): Promise<any> {
  return notAvailable("Restart");
}
