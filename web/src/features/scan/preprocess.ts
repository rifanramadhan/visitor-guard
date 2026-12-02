const targetWidth = 2200

export function preprocess(bitmap: ImageBitmap, degrees: number): HTMLCanvasElement {
  const width = targetWidth
  const height = Math.round((bitmap.height * targetWidth) / bitmap.width)
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const context = canvas.getContext('2d', { willReadFrequently: true })
  if (!context) throw new Error('canvas is unavailable')
  context.fillStyle = '#fff'
  context.fillRect(0, 0, width, height)
  context.translate(width / 2, height / 2)
  context.rotate((degrees * Math.PI) / 180)
  context.drawImage(bitmap, -width / 2, -height / 2, width, height)
  const image = context.getImageData(0, 0, width, height)
  flattenLight(image)
  context.putImageData(image, 0, 0)
  return canvas
}

function flattenLight({ data, width, height }: ImageData) {
  const stride = width + 1
  const gray = new Float32Array(width * height)
  const sums = new Float64Array(stride * (height + 1))
  for (let y = 0; y < height; y++) {
    let row = 0
    for (let x = 0; x < width; x++) {
      const i = y * width + x
      gray[i] = 0.3 * data[4 * i] + 0.59 * data[4 * i + 1] + 0.11 * data[4 * i + 2]
      row += gray[i]
      sums[(y + 1) * stride + x + 1] = sums[y * stride + x + 1] + row
    }
  }
  const radius = Math.round(width / 50)
  for (let y = 0; y < height; y++) {
    const top = Math.max(0, y - radius)
    const bottom = Math.min(height, y + radius + 1)
    for (let x = 0; x < width; x++) {
      const left = Math.max(0, x - radius)
      const right = Math.min(width, x + radius + 1)
      const sum =
        sums[bottom * stride + right] - sums[top * stride + right] - sums[bottom * stride + left] + sums[top * stride + left]
      const mean = Math.max(1, sum / ((right - left) * (bottom - top)))
      const i = y * width + x
      data[4 * i] = data[4 * i + 1] = data[4 * i + 2] = (gray[i] / mean - 0.5) * 440
    }
  }
}
