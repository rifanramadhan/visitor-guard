import { cpSync } from 'node:fs'

const files = {
  'tesseract.js/dist/worker.min.js': 'worker.min.js',
  'tesseract.js-core/tesseract-core-simd-lstm.wasm.js': 'core.wasm.js',
  '@tesseract.js-data/ind/4.0.0_best_int/ind.traineddata.gz': 'ind.traineddata.gz',
}

for (const [source, target] of Object.entries(files)) {
  cpSync(new URL(`../node_modules/${source}`, import.meta.url), new URL(`../public/ocr/${target}`, import.meta.url))
}
