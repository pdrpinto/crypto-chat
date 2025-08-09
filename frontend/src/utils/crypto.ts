// Criptografia simétrica no cliente usando Web Crypto AES-GCM
// Compatível com o backend que já derivou a chave AEAD na sessão.

export async function importAesKeyFromBase64(rawKeyB64: string): Promise<CryptoKey> {
  const raw = Uint8Array.from(atob(rawKeyB64), (c) => c.charCodeAt(0))
  return crypto.subtle.importKey(
    'raw',
    raw,
    { name: 'AES-GCM' },
    false,
    ['encrypt', 'decrypt']
  )
}

export async function encryptAeadAesGcm(aesKey: CryptoKey, plaintext: string): Promise<{ nonceB64: string; dataB64: string }> {
  const nonce = crypto.getRandomValues(new Uint8Array(12))
  const encoder = new TextEncoder()
  const ct = await crypto.subtle.encrypt(
    { name: 'AES-GCM', iv: nonce },
    aesKey,
    encoder.encode(plaintext)
  )
  const data = new Uint8Array(ct)
  const nonceB64 = btoa(String.fromCharCode(...nonce))
  const dataB64 = btoa(String.fromCharCode(...data))
  return { nonceB64, dataB64 }
}

export async function decryptAeadAesGcm(aesKey: CryptoKey, nonceB64: string, dataB64: string): Promise<string> {
  const nonce = Uint8Array.from(atob(nonceB64), (c) => c.charCodeAt(0))
  const data = Uint8Array.from(atob(dataB64), (c) => c.charCodeAt(0))
  const pt = await crypto.subtle.decrypt(
    { name: 'AES-GCM', iv: nonce },
    aesKey,
    data
  )
  const decoder = new TextDecoder()
  return decoder.decode(pt)
}



