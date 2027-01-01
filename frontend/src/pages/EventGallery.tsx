import { useCallback, useEffect, useMemo, useRef, useState, type ChangeEvent, type FormEvent } from 'react'
import { useParams } from 'react-router-dom'
import { ImagePlus, Link2, Search } from 'lucide-react'
import { ApiError, getEvent, listMyPhotos, registerGuest, uploadPhoto, type Photo, type PicoEvent } from '../services/api'
import ContactSheet from '../components/ContactSheet'
import Mark from '../components/Mark'
import { Loading, LoadError } from '../components/States'
import { dayRange, messageOf, plural } from '../lib/format'
import { shrinkPhoto } from '../lib/shrinkPhoto'
import { usePhotos } from '../lib/usePhotos'
import { useToastStore } from '../stores/toast'

const SEARCH_DELAY_MS = 300

export default function EventGallery() {
  const { slug = '' } = useParams()
  const [event, setEvent] = useState<PicoEvent | null>(null)
  const [problem, setProblem] = useState<{ status: number; message: string } | null>(null)

  const load = useCallback(async () => {
    setProblem(null)
    try {
      const res = await getEvent(slug)
      setEvent(res.event)
    } catch (err) {
      setProblem({ status: err instanceof ApiError ? err.status : 0, message: messageOf(err, 'The server did not answer.') })
    }
  }, [slug])

  useEffect(() => {
    load()
  }, [load])

  if (event) return <Gallery event={event} />

  return (
    <main className="mx-auto min-h-full max-w-md px-4 py-10">
      <Mark size={40} />
      <div className="mt-6">
        {!problem && <Loading what="the event" />}
        {problem?.status === 410 && (
          <>
            <h1 className="text-3xl font-semibold">This event is closed</h1>
            <p className="mt-2 text-text-muted">The gallery no longer opens. Ask the host if you still need a photo.</p>
          </>
        )}
        {problem?.status === 404 && (
          <>
            <h1 className="text-3xl font-semibold">No event at this address</h1>
            <p className="mt-2 text-text-muted">Scan the code again, or ask the host for the link.</p>
          </>
        )}
        {problem && ![404, 410].includes(problem.status) && <LoadError what="the event" message={problem.message} onRetry={load} />}
      </div>
    </main>
  )
}

function Gallery({ event }: { event: PicoEvent }) {
  const { slug } = event
  const tokenKey = `guest_${slug}`
  const [token, setToken] = useState(() => localStorage.getItem(tokenKey))
  const [name, setName] = useState('')
  const [joining, setJoining] = useState(false)
  const [mine, setMine] = useState<Photo[]>([])
  const [onlyMine, setOnlyMine] = useState(false)
  const [typed, setTyped] = useState('')
  const [search, setSearch] = useState('')
  const [progress, setProgress] = useState('')
  const picker = useRef<HTMLInputElement>(null)
  const addToast = useToastStore((s) => s.addToast)
  const sheet = usePhotos(slug, search)

  useEffect(() => {
    const timer = window.setTimeout(() => setSearch(typed.trim()), SEARCH_DELAY_MS)
    return () => window.clearTimeout(timer)
  }, [typed])

  const loadMine = useCallback(async () => {
    if (!token) return
    try {
      const res = await listMyPhotos(slug, token, event.guest_photo_limit)
      setMine(res.photos || [])
    } catch (err) {
      // The server no longer knows this guest: ask for the name again.
      if (err instanceof ApiError && err.status === 401) {
        localStorage.removeItem(tokenKey)
        setToken(null)
      }
    }
  }, [slug, token, tokenKey, event.guest_photo_limit])

  useEffect(() => {
    loadMine()
  }, [loadMine])

  const mineIds = useMemo(() => new Set(mine.map((p) => p.id)), [mine])
  const left = Math.max(0, event.guest_photo_limit - mine.length)

  const join = async (e: FormEvent) => {
    e.preventDefault()
    setJoining(true)
    try {
      const res = await registerGuest(slug, name.trim())
      // `token` is the usable one; guest.guest_token holds its hash.
      localStorage.setItem(tokenKey, res.token)
      setToken(res.token)
    } catch (err) {
      addToast(messageOf(err, 'That did not work. Try again.'), 'error')
    }
    setJoining(false)
  }

  const upload = async (e: ChangeEvent<HTMLInputElement>) => {
    const files = Array.from(e.target.files || []).slice(0, left)
    e.target.value = ''
    if (!token || files.length === 0) return

    let done = 0
    let failure = ''
    for (const file of files) {
      setProgress(files.length > 1 ? `Adding ${done + 1} of ${files.length}` : 'Adding your photo')
      try {
        await uploadPhoto(slug, token, await shrinkPhoto(file))
        done++
      } catch (err) {
        failure = messageOf(err, 'The upload failed.')
        // The server no longer knows this guest: ask for the name again.
        if (err instanceof ApiError && err.status === 401) {
          localStorage.removeItem(tokenKey)
          setToken(null)
          failure = 'Type your name again to go on.'
        }
        break
      }
    }
    setProgress('')
    if (failure) addToast(`${done} of ${files.length} added. ${failure}`, 'error')
    else addToast(`${plural(done, 'photo')} added`, 'success')
    if (done > 0) {
      sheet.reload()
      loadMine()
    }
  }

  const copyLink = async () => {
    try {
      await navigator.clipboard.writeText(`${window.location.origin}/e/${slug}`)
      addToast('Link copied', 'success')
    } catch {
      addToast('The link was not copied. Copy it from the address bar.', 'error')
    }
  }

  const shown = onlyMine ? mine : sheet.photos

  return (
    <div className="flex min-h-full flex-col">
      <main className="mx-auto w-full max-w-6xl flex-1 px-4 pb-8 pt-4 md:px-8 md:pt-8">
        <header>
          <div className="flex items-center justify-between">
            <Mark size={32} />
            <button onClick={copyLink} className="btn-outline">
              <Link2 size={20} strokeWidth={1.5} aria-hidden="true" /> Copy link
            </button>
          </div>
          <h1 className="mt-5 break-words text-3xl font-semibold md:text-headline">{event.name}</h1>
          <p className="mt-2 text-text-muted">
            {dayRange(event.start_date, event.end_date)}, {plural(sheet.total, 'photo')}
          </p>
          {event.description && <p className="mt-3 max-w-prose">{event.description}</p>}
        </header>

        {!token && (
          <form onSubmit={join} className="card mt-6 max-w-xl">
            <h2 className="text-lg font-semibold">Add your photos</h2>
            <p className="mt-1 text-text-muted">You can add up to {plural(event.guest_photo_limit, 'photo')}.</p>
            <label htmlFor="guest-name" className="label mt-4">
              Your name
            </label>
            <div className="flex flex-col gap-3 sm:flex-row">
              <input id="guest-name" className="input" autoComplete="name" required value={name} onChange={(e) => setName(e.target.value)} />
              <button type="submit" disabled={joining} className="btn-primary shrink-0">
                {joining ? 'One moment' : 'Continue'}
              </button>
            </div>
          </form>
        )}

        <div className="mb-3 mt-6 flex flex-col gap-3 sm:flex-row sm:items-center">
          {token && (
            <div role="group" aria-label="Which photos" className="flex gap-1 rounded-md border border-border-strong bg-surface">
              {[false, true].map((value) => (
                <button
                  key={String(value)}
                  onClick={() => setOnlyMine(value)}
                  aria-pressed={onlyMine === value}
                  className={`min-h-11 flex-1 whitespace-nowrap rounded-md px-4 font-semibold transition-colors duration-fast ${
                    onlyMine === value ? 'bg-text text-surface' : 'text-text-muted hover:text-text'
                  }`}
                >
                  {value ? `Yours (${mine.length})` : 'All photos'}
                </button>
              ))}
            </div>
          )}
          {!onlyMine && (
            <div className="relative sm:max-w-sm sm:flex-1">
              <Search size={20} strokeWidth={1.5} aria-hidden="true" className="absolute left-3 top-3 text-text-muted" />
              <input
                type="search"
                aria-label="Search by guest or file name"
                placeholder="Guest or file name"
                className="input pl-10"
                value={typed}
                onChange={(e) => setTyped(e.target.value)}
              />
            </div>
          )}
        </div>

        {shown.length > 0 && (
          <ContactSheet photos={shown} numbers={sheet.numbers} mine={mineIds} allowDownload={event.allow_downloads} />
        )}

        {!onlyMine && sheet.error && <LoadError what="the photos" message={sheet.error} onRetry={sheet.reload} />}
        {!onlyMine && sheet.loading && shown.length === 0 && <Loading what="photos" />}
        {!onlyMine && sheet.hasMore && !sheet.error && (
          <button onClick={sheet.loadMore} disabled={sheet.loading} className="btn-outline mt-4 w-full">
            {sheet.loading ? 'Loading' : 'Show more photos'}
          </button>
        )}
        {shown.length === 0 && (onlyMine || (!sheet.loading && !sheet.error)) && (
          <p className="on-film rounded-sm bg-film px-5 py-12 text-center text-surface">
            {onlyMine
              ? 'You have not added a photo yet.'
              : search
                ? `Nothing found for "${search}".`
                : 'The sheet is still empty. The first photo gets number 1.'}
          </p>
        )}
      </main>

      {token && (
        <div className="sticky bottom-0 border-t border-border bg-surface">
          <div className="mx-auto flex max-w-6xl items-center gap-4 px-4 py-3 md:px-8">
            <p className="flex-1 text-sm" role="status">
              {progress || (left > 0 ? `You can add ${left} more` : `You added all ${event.guest_photo_limit} of your photos`)}
            </p>
            {/* Naming the types makes iPhones convert HEIC to JPEG, which the server needs. */}
            <input
              ref={picker}
              type="file"
              accept="image/jpeg,image/png,image/webp"
              multiple
              onChange={upload}
              className="hidden"
              aria-label="Choose photos"
            />
            <button onClick={() => picker.current?.click()} disabled={!!progress || left === 0} className="btn-primary">
              <ImagePlus size={20} strokeWidth={1.5} aria-hidden="true" /> Add photos
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
