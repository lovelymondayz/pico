import { useEffect, useRef, useState } from 'react'
import { ChevronLeft, ChevronRight, Download, X } from 'lucide-react'
import type { Photo } from '../services/api'

interface ContactSheetProps {
  photos: Photo[]
  /** Frame number per photo id: 1 is the first photo of the event. */
  numbers: Map<string, number>
  /** Ids of the guest's own photos. These get the pencil mark. */
  mine?: Set<string>
  allowDownload?: boolean
}

/** Grease-pencil circle, the way an editor marks a frame on a contact sheet. */
function PencilMark() {
  return (
    <svg viewBox="0 0 100 100" aria-hidden="true" className="pointer-events-none absolute inset-0 h-full w-full">
      <path
        d="M70 13C44 3 12 18 9 48c-3 29 21 44 46 42 27-2 38-24 36-46C89 22 68 9 41 13"
        fill="none"
        strokeWidth="5"
        strokeLinecap="round"
        className="stroke-film-mark"
      />
    </svg>
  )
}

/** The event's photos as a contact sheet: numbered frames on film. Pico's signature. */
export default function ContactSheet({ photos, numbers, mine, allowDownload }: ContactSheetProps) {
  const [open, setOpen] = useState<number | null>(null)

  const nameOf = (photo: Photo) => (numbers.has(photo.id) ? `Photo ${numbers.get(photo.id)}` : 'Photo')

  return (
    <>
      <ul className="on-film grid grid-cols-3 gap-x-2 gap-y-1 rounded-sm bg-film p-2 sm:grid-cols-4 sm:p-3 lg:grid-cols-6">
        {photos.map((photo, i) => {
          const own = mine?.has(photo.id)
          return (
            <li key={photo.id}>
              <button
                onClick={() => setOpen(i)}
                aria-label={`${nameOf(photo)}${own ? ', yours' : ''}, open`}
                className="relative block aspect-square w-full bg-film-frame"
              >
                <img src={photo.thumbnail_url || photo.url} alt="" loading="lazy" className="h-full w-full object-cover" />
                {own && <PencilMark />}
              </button>
              <p aria-hidden="true" className="flex min-h-5 justify-between text-xs leading-5 text-film-mark">
                <span>{numbers.get(photo.id)}</span>
                {own && <span>yours</span>}
              </p>
            </li>
          )
        })}
      </ul>
      {open !== null && photos[open] && (
        <Viewer
          photo={photos[open]}
          name={nameOf(photos[open])}
          allowDownload={allowDownload}
          onPrevious={open > 0 ? () => setOpen(open - 1) : undefined}
          onNext={open < photos.length - 1 ? () => setOpen(open + 1) : undefined}
          onClose={() => setOpen(null)}
        />
      )}
    </>
  )
}

interface ViewerProps {
  photo: Photo
  name: string
  allowDownload?: boolean
  onPrevious?: () => void
  onNext?: () => void
  onClose: () => void
}

function Viewer({ photo, name, allowDownload, onPrevious, onNext, onClose }: ViewerProps) {
  const ref = useRef<HTMLDialogElement>(null)

  // showModal gives the focus trap, Escape and focus return for free.
  useEffect(() => {
    ref.current?.showModal()
  }, [])

  const button = 'icon-btn text-surface hover:bg-film-frame disabled:opacity-40'

  return (
    <dialog
      ref={ref}
      aria-label={name}
      onClose={onClose}
      onKeyDown={(e) => {
        if (e.key === 'ArrowLeft') onPrevious?.()
        if (e.key === 'ArrowRight') onNext?.()
      }}
      className="on-film m-0 h-full max-h-none w-full max-w-none bg-film p-0 text-surface"
    >
      <div className="flex h-full flex-col">
        <div className="flex items-center justify-between px-2 py-2">
          <p className="px-2 text-film-mark">{name}</p>
          <button onClick={() => ref.current?.close()} aria-label="Close" className={button}>
            <X size={24} strokeWidth={1.5} aria-hidden="true" />
          </button>
        </div>
        <div className="flex min-h-0 flex-1 items-center justify-center px-2">
          <img src={photo.url} alt={name} className="max-h-full max-w-full object-contain" />
        </div>
        <div className="flex items-center justify-between px-2 py-3">
          <button onClick={onPrevious} disabled={!onPrevious} aria-label="Previous photo" className={button}>
            <ChevronLeft size={24} strokeWidth={1.5} aria-hidden="true" />
          </button>
          {allowDownload && (
            <a href={photo.url} download={photo.original_filename} className="btn text-surface hover:bg-film-frame">
              <Download size={20} strokeWidth={1.5} aria-hidden="true" /> Save photo
            </a>
          )}
          <button onClick={onNext} disabled={!onNext} aria-label="Next photo" className={button}>
            <ChevronRight size={24} strokeWidth={1.5} aria-hidden="true" />
          </button>
        </div>
      </div>
    </dialog>
  )
}
