export type PaperBarcodeCandidate = {
  id: number
  paperCode: string
}

const paperCodePattern = /^BG[0-9A-F]{16}$/i

export function normalizePaperBarcodeValue(value: string): string | undefined {
  const code = String(value || '')
    .trim()
    .toUpperCase()
  return paperCodePattern.test(code) ? code : undefined
}

export function findPaperByBarcode<T extends PaperBarcodeCandidate>(
  papers: T[],
  barcodeValue: string
): T | undefined {
  const code = normalizePaperBarcodeValue(barcodeValue)
  if (!code) return undefined
  return papers.find(
    (paper) =>
      String(paper.paperCode || '')
        .trim()
        .toUpperCase() === code
  )
}

export async function detectPaperCodeFromImages(images: File[]): Promise<string | undefined> {
  if (!images.length || typeof URL === 'undefined' || typeof URL.createObjectURL !== 'function') {
    return undefined
  }

  const { BrowserMultiFormatOneDReader } = await import('@zxing/browser')
  const reader = new BrowserMultiFormatOneDReader(undefined, {
    delayBetweenScanAttempts: 0,
    delayBetweenScanSuccess: 0
  })

  for (const image of images) {
    const objectURL = URL.createObjectURL(image)
    try {
      const result = await reader.decodeFromImageUrl(objectURL)
      const code = normalizePaperBarcodeValue(result.getText())
      if (code) return code
    } catch {
      // A page without a barcode is expected; continue scanning the remaining photos.
    } finally {
      URL.revokeObjectURL(objectURL)
    }
  }
  return undefined
}
