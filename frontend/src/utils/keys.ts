import nacl from 'tweetnacl'

export function bytesToBase64(bytes: Uint8Array): string {
  let binary = ''
  for (let i = 0; i < bytes.length; i++) binary += String.fromCharCode(bytes[i])
  return btoa(binary)
}

export function base64ToBytes(b64: string): Uint8Array {
  const bin = atob(b64)
  const arr = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) arr[i] = bin.charCodeAt(i)
  return arr
}

// Gera par de chaves Curve25519 (X25519 compatível) usando TweetNaCl
export function generateClientKeys() {
  const kp = nacl.box.keyPair()
  const privateKey = bytesToBase64(kp.secretKey)
  const publicKey = bytesToBase64(kp.publicKey)
  return { privateKey, publicKey }
}

// Deriva chave AES-GCM (256) a partir do DH X25519 entre priv local e pub do peer
export async function deriveAesKeyFromPeer(peerPubB64: string, privateKeyB64: string): Promise<CryptoKey> {
  const peerPub = base64ToBytes(peerPubB64)
  const priv = base64ToBytes(privateKeyB64)
  const shared = nacl.scalarMult(priv, peerPub)
  return crypto.subtle.importKey('raw', shared.buffer as ArrayBuffer, { name: 'AES-GCM' }, false, ['encrypt', 'decrypt'])
}


