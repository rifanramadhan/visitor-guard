import { detectType, isSettled, mergeIdentities, parseIdentity, type DocumentType, type Identity } from './parseIdentity'
import { preprocess } from './preprocess'

const angles = [0, 5, -5, 8, -8, 12, -12]

export type Reading = { type: DocumentType; identity: Identity }

export async function readIdentity(
  photo: Blob,
  requested: DocumentType | null,
  fallback: DocumentType,
  signal: AbortSignal,
): Promise<Reading> {
  const { createWorker, PSM } = await import('tesseract.js')
  const bitmap = await createImageBitmap(photo)
  signal.throwIfAborted()
  const worker = await createWorker('ind', 1, {
    workerPath: '/ocr/worker.min.js',
    corePath: '/ocr/core.wasm.js',
    langPath: new URL('/ocr', location.origin).href,
    workerBlobURL: false,
    cacheMethod: 'none',
  })
  try {
    await worker.setParameters({ tessedit_pageseg_mode: PSM.SINGLE_BLOCK })
    const texts: string[] = []
    let reading: Reading = { type: fallback, identity: {} }
    for (const angle of angles) {
      signal.throwIfAborted()
      const { data } = await worker.recognize(preprocess(bitmap, angle))
      texts.push(data.text)
      const type = requested ?? detectType(texts.join('\n')) ?? fallback
      const identities = texts.map((text) => parseIdentity(text, type))
      reading = { type, identity: mergeIdentities(identities) }
      if (isSettled(identities)) break
    }
    signal.throwIfAborted()
    return reading
  } finally {
    bitmap.close()
    await worker.terminate()
  }
}
