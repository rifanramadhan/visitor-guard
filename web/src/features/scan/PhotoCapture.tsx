import { Camera, RotateCcw, Upload } from 'lucide-react'
import { useEffect, useRef, useState, type ChangeEvent } from 'react'
import { Button } from '../../components/Button'

type Props = { photo: Blob | null; onChange: (photo: Blob | null) => void; error?: string }

export function PhotoCapture({ photo, onChange, error }: Props) {
  const video = useRef<HTMLVideoElement>(null)
  const picker = useRef<HTMLInputElement>(null)
  const mounted = useRef(true)
  const [stream, setStream] = useState<MediaStream | null>(null)
  const [preview, setPreview] = useState('')
  const [problem, setProblem] = useState('')

  useEffect(() => {
    mounted.current = true
    return () => {
      mounted.current = false
    }
  }, [])

  useEffect(() => {
    if (video.current) video.current.srcObject = stream
    return () => stream?.getTracks().forEach((track) => track.stop())
  }, [stream])

  useEffect(() => {
    if (!photo) return
    const url = URL.createObjectURL(photo)
    setPreview(url)
    return () => URL.revokeObjectURL(url)
  }, [photo])

  async function start() {
    setProblem('')
    try {
      const next = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: 'environment', width: { ideal: 1920 } },
      })
      if (!mounted.current) return next.getTracks().forEach((track) => track.stop())
      onChange(null)
      setStream(next)
    } catch {
      setProblem('Kamera tidak dapat dipakai. Izinkan kamera di browser (HTTPS atau localhost), atau unggah foto.')
    }
  }

  function capture() {
    const source = video.current
    if (!source?.videoWidth) return
    const canvas = document.createElement('canvas')
    canvas.width = source.videoWidth
    canvas.height = source.videoHeight
    canvas.getContext('2d')?.drawImage(source, 0, 0)
    canvas.toBlob(
      (blob) => {
        onChange(blob)
        setStream(null)
      },
      'image/jpeg',
      0.9,
    )
  }

  function choose(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) return
    if (file.size > 5 * 1024 * 1024) return setProblem('Ukuran foto maksimum 5 MB.')
    setProblem('')
    setStream(null)
    onChange(file)
  }

  return (
    <div className="space-y-4">
      <div className="grid aspect-[8/5] place-items-center overflow-hidden rounded-xl bg-navy-soft text-nav-text">
        {stream && <video ref={video} autoPlay playsInline muted className="size-full object-contain" />}
        {!stream && photo && <img src={preview} alt="Foto identitas yang akan disimpan" className="size-full object-contain" />}
        {!stream && !photo && <p>Belum ada foto</p>}
      </div>
      {(problem || error) && (
        <p role="alert" className="text-xs text-danger">
          {problem || error}
        </p>
      )}
      <div className="flex flex-wrap gap-3">
        {stream ? (
          <>
            <Button onClick={capture}>
              <Camera size={20} strokeWidth={1.75} aria-hidden />
              Ambil Foto
            </Button>
            <Button variant="secondary" onClick={() => setStream(null)}>
              Batal
            </Button>
          </>
        ) : (
          <Button variant={photo ? 'secondary' : 'primary'} onClick={start}>
            {photo ? <RotateCcw size={20} strokeWidth={1.75} aria-hidden /> : <Camera size={20} strokeWidth={1.75} aria-hidden />}
            {photo ? 'Foto Ulang' : 'Buka Kamera'}
          </Button>
        )}
        <Button variant="secondary" onClick={() => picker.current?.click()}>
          <Upload size={20} strokeWidth={1.75} aria-hidden />
          Unggah Foto
        </Button>
        <input ref={picker} type="file" accept="image/jpeg,image/png" aria-label="Unggah foto" hidden onChange={choose} />
      </div>
    </div>
  )
}
