const tokenKey = "bdrApiToken";

export function getControlToken() {
  return window.localStorage.getItem(tokenKey) || "";
}

export function setControlToken(token: string) {
  window.localStorage.setItem(tokenKey, token.trim());
}

export function clearControlToken() {
  window.localStorage.removeItem(tokenKey);
}
