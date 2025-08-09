export function getBackendWsUrl(path: string): string {
  const backendOrigin = (import.meta as any).env?.VITE_BACKEND_ORIGIN || 'http://localhost:8080'
  const url = new URL(path.startsWith('/') ? path : `/${path}`, backendOrigin)
  const wsScheme = url.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${wsScheme}//${url.host}${url.pathname}${url.search}`
}



