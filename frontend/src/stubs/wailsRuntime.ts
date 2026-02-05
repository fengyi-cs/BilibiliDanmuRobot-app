// Web-mode stub for Wails runtime module.

function notAvailable(fn: string): never {
  throw new Error(`Wails runtime '${fn}' is not available in web mode`);
}

// Common exports (keep minimal; add more if web build ever imports them).
export function LogPrint(_message: string): void {
  notAvailable("LogPrint");
}
