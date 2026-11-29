export function apiUrl(path) {
  return new URL(path, `${window.location.origin}/`).toString();
}

export function webSocketUrl(path) {
  const url = new URL(apiUrl(path));
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  return url.toString();
}