export type DocumentType = 'ktp' | 'sim'

export type Identity = Partial<
  Record<'identity_number' | 'name' | 'birth_place' | 'birth_date' | 'gender' | 'address', string>
>

type Birth = { index: number; place: string; date: string }

const digitLookalikes: Record<string, string> = { O: '0', o: '0', D: '0', I: '1', l: '1', L: '1', '|': '1', S: '5', B: '8', b: '6', '?': '7' }
const simNumber = /\d{4}\s?[-.]\s?\d{4}\s?[-.]\s?\d{6}/
const occupation = /^\W*[56]\s*[.,]|PELAJAR|MAHASISWA|KARYAWAN|SWASTA|WIRA|PEGAWAI|GURU|PETANI|BURUH|\bPNS\b|\bTNI\b|POLRI/

export function detectType(text: string): DocumentType | null {
  if (simNumber.test(text) || /MENGEMUDI|DRIVING/i.test(text)) return 'sim'
  return /\bNIK\b|PROVINSI|Gol\W*Darah|Kel\s*\/\s*Desa/i.test(text) ? 'ktp' : null
}

export function parseIdentity(text: string, type: DocumentType): Identity {
  const lines = text
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean)
  const identity = type === 'ktp' ? parseKtp(lines) : parseSim(lines)
  return Object.fromEntries(Object.entries(identity).filter(([, value]) => value))
}

export function mergeIdentities(identities: Identity[]): Identity {
  const fullestFirst = [...identities].sort((a, b) => Object.keys(b).length - Object.keys(a).length)
  const fields = new Set(fullestFirst.flatMap((identity) => Object.keys(identity) as (keyof Identity)[]))
  return Object.fromEntries([...fields].map((field) => [field, mostCommon(fullestFirst.map((identity) => identity[field]))]))
}

export function isSettled(identities: Identity[]) {
  const { identity_number: number, name, birth_date: date } = mergeIdentities(identities)
  const agreeing = identities.filter((identity) => identity.identity_number === number)
  return Boolean(number && name && date) && agreeing.length >= 2
}

function mostCommon(values: (string | undefined)[]) {
  const present = values.filter(Boolean)
  const votes = (value: string | undefined) => present.filter((other) => other === value).length
  return present.reduce((best, value) => (votes(value) > votes(best) ? value : best), present[0])
}

function parseKtp(lines: string[]): Identity {
  const birth = findBirth(lines)
  return {
    identity_number: findNik(lines),
    name: capitals(valueOf(lines, /\bnama\b/i)) || nameAbove(lines, birth),
    birth_place: birth?.place || capitals(valueOf(lines, /\btempat\b.*?lahir\b/i)),
    birth_date: birth?.date,
    gender: parseGender(valueOf(lines, /\bkelamin\b/i)),
    address: joinAddress([
      valueOf(lines, /\balamat\b/i),
      prefixed('RT/RW ', valueOf(lines, /\brt\s*\/?\s*rw\b/i)),
      valueOf(lines, /\bkel\s*\/?\s*desa\b/i),
      valueOf(lines, /\bkecamatan\b/i),
    ]),
  }
}

function parseSim(lines: string[]): Identity {
  const birth = findBirth(lines)
  const genderIndex = lines.findIndex((line) => /\b(PRIA|WANITA)\b/i.test(line))
  return {
    identity_number: lines.map((line) => line.match(simNumber)?.[0].replace(/\D/g, '')).find(Boolean),
    name: nameAbove(lines, birth),
    birth_place: birth?.place,
    birth_date: birth?.date,
    gender: parseGender(lines[genderIndex] ?? ''),
    address: genderIndex < 0 ? '' : simAddress(lines.slice(genderIndex + 1, genderIndex + 4)),
  }
}

function simAddress(lines: string[]) {
  const end = lines.findIndex((line) => occupation.test(line))
  return joinAddress(end < 0 ? lines : lines.slice(0, end))
}

function valueOf(lines: string[], label: RegExp) {
  const line = lines.find((candidate) => label.test(candidate)) ?? ''
  const match = line.match(label)
  return match ? line.slice((match.index ?? 0) + match[0].length).replace(/^[\s:;.,=-]+/, '') : ''
}

function findNik(lines: string[]) {
  for (const line of lines) {
    const compact = line.replace(/^.*\bNIK\b/i, '').replace(/[\s:;.,-]/g, '')
    if (compact.length < 16 || compact.length > 18) continue
    const digits = [...compact].map((char) => digitLookalikes[char] ?? char).join('').replace(/\D/g, '')
    if (digits.length === 16 && (compact.match(/\d/g)?.length ?? 0) >= 10) return digits
  }
  return ''
}

function findBirth(lines: string[]): Birth | null {
  for (const [index, line] of lines.entries()) {
    const match = line.match(/(\d{2})\s*[-./]\s*(\d{2})\s*[-./]\s*(\d{4})/)
    if (!match) continue
    const iso = `${match[3]}-${match[2]}-${match[1]}`
    const date = new Date(`${iso}T00:00:00Z`)
    const real = !Number.isNaN(date.getTime()) && date.toISOString().startsWith(iso)
    const place = capitals(line.slice(0, match.index).replace(/^.*lahir\b/i, ''))
    if (real && place && date.getTime() < Date.now()) return { index, place, date: iso }
  }
  return null
}

function nameAbove(lines: string[], birth: Birth | null) {
  return birth ? capitals(lines[birth.index - 1] ?? '') : ''
}

function parseGender(value: string) {
  if (/perempuan|wanita/i.test(value)) return 'female'
  return /laki|pria/i.test(value) ? 'male' : ''
}

function capitals(value: string) {
  const runs = value.match(/\b[A-Z][A-Z'.]+(?: +[A-Z][A-Z'.]*)*\b/g) ?? []
  return runs.reduce((longest, run) => (run.length > longest.length ? run : longest), '').replace(/\s+/g, ' ')
}

function tidyLine(line: string) {
  const tokens = line.split(/\s+/)
  const isNoise = (token: string) => /[a-z]/.test(token) || !/[A-Z0-9]{2}|^\d+$/.test(token)
  while (tokens.length > 0 && (isNoise(tokens[0]) || /^\W*[A-Z0-9]?\W?\d\W*$/.test(tokens[0]))) tokens.shift()
  const end = tokens.findIndex(isNoise)
  const tidy = (end < 0 ? tokens : tokens.slice(0, end)).join(' ')
  return /[A-Z]{4}|\d{3}/.test(tidy) ? tidy : ''
}

const prefixed = (prefix: string, value: string) => (value ? prefix + value : '')

const joinAddress = (parts: string[]) => parts.map(tidyLine).filter(Boolean).join(', ')
