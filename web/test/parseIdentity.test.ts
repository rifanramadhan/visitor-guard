import assert from 'node:assert/strict'
import test from 'node:test'
import { detectType, isSettled, mergeIdentities, parseIdentity } from '../src/features/scan/parseIdentity.ts'

test('reads a KTP and fixes lookalike digits', () => {
  const text = `PROVINSI JAWA BARAT
KOTA BANDUNG
NIK : 32750819O488OOO4
Nama : CONTOH NAMA TAMU
Tempat/Tgl Lahir : BANDUNG, 19-04-1988
Jenis Kelamin : LAKI-LAKI Gol. Darah : O
Alamat : JL. CONTOH NO. 42
RT/RW : 002/005
Kel/Desa : CITARUM
Kecamatan : BANDUNG WETAN
Agama : ISLAM`
  assert.deepEqual(parseIdentity(text, 'ktp'), {
    identity_number: '3275081904880004',
    name: 'CONTOH NAMA TAMU',
    birth_place: 'BANDUNG',
    birth_date: '1988-04-19',
    gender: 'male',
    address: 'JL. CONTOH NO. 42, RT/RW 002/005, CITARUM, BANDUNG WETAN',
  })
})

test('reads a SIM', () => {
  const text = `SURAT IZIN MENGEMUDI
1234-5678-901234
1. CONTOH NAMA
2. JAKARTA, 12-08-1992
3. O - WANITA
4. JL. CONTOH 1`
  assert.deepEqual(parseIdentity(text, 'sim'), {
    identity_number: '12345678901234',
    name: 'CONTOH NAMA',
    birth_place: 'JAKARTA',
    birth_date: '1992-08-12',
    gender: 'female',
    address: 'JL. CONTOH 1',
  })
})

test('leaves unreadable values out', () => {
  assert.deepEqual(parseIdentity('NIK : 12345\nTempat/Tgl Lahir : BANDUNG, 31-02-1988\nabc', 'ktp'), { birth_place: 'BANDUNG' })
})

test('reads a noisy tilted SIM without item numbers', () => {
  const text = `SUR Mn e aa Oa
- a- 1234-5678-901234
. 1. CONTOH NAMA TAMU
V2 JAKARTA, 12-08-1992
pa 3. O-PRIA . Ay
7. L4. DS.CONTOH 04/03 x NS
N -. 51. KEC.CONTOHAN Nan
TT 5 PELAJAR/MHS Ba
6. JATIM 0OZ 24-02-2099`
  assert.equal(detectType(text), 'sim')
  assert.deepEqual(parseIdentity(text, 'sim'), {
    identity_number: '12345678901234',
    name: 'CONTOH NAMA TAMU',
    birth_place: 'JAKARTA',
    birth_date: '1992-08-12',
    gender: 'male',
    address: 'DS.CONTOH 04/03, KEC.CONTOHAN',
  })
})

test('detects a KTP and prefers the fuller reading', () => {
  assert.equal(detectType('PROVINSI CONTOH'), 'ktp')
  assert.equal(detectType('acak'), null)
  assert.deepEqual(mergeIdentities([{ name: 'A', gender: 'male' }, { name: 'B' }]), { name: 'A', gender: 'male' })
})

test('outvotes a misread digit', () => {
  const read = (identity_number: string) => ({ identity_number, name: 'A', birth_date: '1990-01-01' })
  assert.equal(isSettled([read('4'), read('1')]), false)
  assert.equal(isSettled([read('4'), read('1'), read('1')]), true)
  assert.equal(mergeIdentities([read('4'), read('1'), read('1')]).identity_number, '1')
})
