// Web-mode stub for Wails bindings.
// In `dist-web` we don't generate `frontend/wailsjs/*`, but legacy GUI pages
// still import these modules. This file lets web builds succeed.

function notAvailable(fn: string): never {
  throw new Error(`Wails binding '${fn}' is not available in web mode`);
}

export async function ReadConfig(): Promise<any> {
  return notAvailable("ReadConfig");
}

export async function WriteConfig(_payload: string): Promise<any> {
  return notAvailable("WriteConfig");
}
