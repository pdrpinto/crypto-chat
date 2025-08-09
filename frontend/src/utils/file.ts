import { encryptAeadAesGcm, decryptAeadAesGcm } from './crypto'

export interface ChunkMeta {
  index: number
  total: number
  nonceB64: string
  dataB64: string
}

export interface EncManifest {
  fileName: string
  mime: string
  total: number
  createdAt: number
  chunks: { index: number; nonceB64: string; dataB64: string }[]
}

export async function readFileAsArrayBuffer(file: File): Promise<ArrayBuffer> {
  return await file.arrayBuffer()
}

export async function compressBytesPako(data: Uint8Array): Promise<Uint8Array> {
  const { deflate } = await import('pako')
  return deflate(data)
}

export function splitIntoChunks(data: Uint8Array, chunkSize = 256 * 1024): Uint8Array[] {
  const chunks: Uint8Array[] = []
  for (let i = 0; i < data.length; i += chunkSize) {
    chunks.push(data.subarray(i, Math.min(i + chunkSize, data.length)))
  }
  return chunks
}

export async function encryptChunks(
  aeadKey: CryptoKey,
  chunks: Uint8Array[],
  onProgress?: (p: number) => void
): Promise<ChunkMeta[]> {
  const metas: ChunkMeta[] = []
  for (let i = 0; i < chunks.length; i++) {
    // Evita stack overflow por uso de spread em grandes arrays
    const chunk = chunks[i]
    let text = ''
    // Concatenação incremental segura para tamanhos grandes
    const block = 8 * 1024
    for (let off = 0; off < chunk.length; off += block) {
      const end = Math.min(off + block, chunk.length)
      let part = ''
      for (let j = off; j < end; j++) part += String.fromCharCode(chunk[j])
      text += part
    }
    const { nonceB64, dataB64 } = await encryptAeadAesGcm(aeadKey, text)
    metas.push({ index: i, total: chunks.length, nonceB64, dataB64 })
    if (onProgress) onProgress(Math.round(((i + 1) / chunks.length) * 100))
  }
  return metas
}

export function buildUploadPayload(metas: ChunkMeta[], fileName: string, mime: string) {
  const manifest = {
    fileName,
    mime,
    total: metas.length,
    createdAt: Date.now(),
    chunks: metas.map(({ index, nonceB64, dataB64 }) => ({ index, nonceB64, dataB64 })),
  }
  const json = JSON.stringify(manifest)
  return new TextEncoder().encode(json)
}

function strToBytes(str: string): Uint8Array {
  const out = new Uint8Array(str.length)
  for (let i = 0; i < str.length; i++) out[i] = str.charCodeAt(i)
  return out
}

export async function parseManifestFromArrayBuffer(buf: ArrayBuffer): Promise<EncManifest> {
  const text = new TextDecoder().decode(new Uint8Array(buf))
  return JSON.parse(text) as EncManifest
}

export async function decryptManifestToCompressedBytes(
  aeadKey: CryptoKey,
  manifest: EncManifest,
  onProgress?: (p: number) => void
): Promise<Uint8Array> {
  const parts: Uint8Array[] = []
  const total = manifest.chunks.length
  for (let i = 0; i < total; i++) {
    const c = manifest.chunks[i]
    const plain = await decryptAeadAesGcm(aeadKey, c.nonceB64, c.dataB64)
    parts.push(strToBytes(plain))
    if (onProgress) onProgress(Math.round(((i + 1) / total) * 100))
  }
  const size = parts.reduce((s, p) => s + p.length, 0)
  const out = new Uint8Array(size)
  let offset = 0
  for (const p of parts) {
    out.set(p, offset)
    offset += p.length
  }
  return out
}

export async function inflateCompressedBytes(data: Uint8Array): Promise<Uint8Array> {
  const { inflate } = await import('pako')
  return inflate(data)
}

export function saveBytesAsFile(bytes: Uint8Array, fileName: string, mime: string) {
  const blob = new Blob([bytes.buffer as ArrayBuffer], { type: mime || 'application/octet-stream' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = fileName
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}


