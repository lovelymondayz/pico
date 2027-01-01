import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { ArrowLeft, Download, ExternalLink, Link2 } from 'lucide-react'
import { closeEvent, downloadPhotosZip, getEventByID, type PicoEvent } from '../services/api'
import ContactSheet from '../components/ContactSheet'
import { EventStatus, LoadError, Loading } from '../components/States'
import { dayRange, messageOf } from '../lib/format'
import { usePhotos } from '../lib/usePhotos'
import { useToastStore } from '../stores/toast'

export default function EventDetail() {
  const { id = '' } = useParams()
  const [event, setEvent] = useState<PicoEvent | null>(null)
  const [error, setError] = useState('')
  const [zipping, setZipping] = useState(false)
  const addToast = useToastStore((s) => s.addToast)
  const navigate = useNavigate()
  const sheet = usePhotos(event?.slug, '', event?.id)

  const load = useCallback(async () => {
    setError('')
    try {
      const res = await getEventByID(id)
      setEvent(res.event)
    } catch (err) {
      const message = messageOf(err, 'The server did not answer.')
      setError(/not found/i.test(message) ? 'It does not exist, or it was removed. Pick one from your events.' : message)
    }
  }, [id])

  useEffect(() => {
    load()
  }, [load])

  const back = (
    <Link to="/dashboard" className="mb-2 inline-flex min-h-11 items-center gap-2 text-text-muted hover:text-text">
      <ArrowLeft size={20} strokeWidth={1.5} aria-hidden="true" /> Your events
    </Link>
  )

  if (!event) {
    return (
      <div>
        {back}
        {error ? <LoadError what="this event" message={error} onRetry={load} /> : <Loading what="the event" />}
      </div>
    )
  }

  const active = event.status === 'active'
  const guestPath = `/e/${event.slug}`
  const guestLink = window.location.origin + guestPath
  const qr = `/api/v1/business/events/${event.id}/qr`

  const copyLink = async () => {
    try {
      await navigator.clipboard.writeText(guestLink)
      addToast('Link copied', 'success')
    } catch {
      addToast('The link was not copied. Select it and copy it by hand.', 'error')
    }
  }

  const download = async () => {
    setZipping(true)
    try {
      const url = URL.createObjectURL(await downloadPhotosZip(event.id))
      const a = document.createElement('a')
      a.href = url
      a.download = `${event.slug}.zip`
      a.click()
      URL.revokeObjectURL(url)
    } catch (err) {
      addToast(messageOf(err, 'The download failed. Try again.'), 'error')
    }
    setZipping(false)
  }

  const close = async () => {
    if (!confirm('Close this event? Guests can no longer open the gallery or add photos. This cannot be undone.')) return
    try {
      await closeEvent(event.id)
      addToast('Event closed', 'success')
      navigate('/dashboard')
    } catch (err) {
      addToast(messageOf(err, 'The event was not closed. Try again.'), 'error')
    }
  }

  const facts = [
    ['Photos', `${sheet.total} of ${event.total_photo_limit}`],
    ['Per guest', String(event.guest_photo_limit)],
    ['Downloads', event.allow_downloads ? 'On' : 'Off'],
  ]

  return (
    <div>
      {back}
      <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
        <h1 className="break-words text-3xl font-semibold">{event.name}</h1>
        <EventStatus status={event.status} />
      </div>
      <p className="mt-1 text-text-muted">{dayRange(event.start_date, event.end_date)}</p>
      {event.description && <p className="mt-3 max-w-prose">{event.description}</p>}

      <div className="mt-6 grid gap-6 lg:grid-cols-3">
        {active && (
          <section aria-labelledby="invite" className="card flex flex-col gap-6 sm:flex-row lg:col-span-2">
            <img src={qr} alt="QR code that opens the guest gallery" className="aspect-square w-full max-w-56 self-center border border-border sm:self-start" />
            <div className="min-w-0 flex-1">
              <h2 id="invite" className="text-xl font-semibold">
                Invite your guests
              </h2>
              <p className="mt-1 text-text-muted">Print the code for the tables, or send the link.</p>
              <p className="mt-4 break-all rounded-md bg-surface-alt p-3 text-sm">{guestLink}</p>
              <div className="mt-4 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
                <button onClick={copyLink} className="btn-primary">
                  <Link2 size={20} strokeWidth={1.5} aria-hidden="true" /> Copy link
                </button>
                <a href={qr} download={`qr-${event.slug}.png`} className="btn-outline">
                  <Download size={20} strokeWidth={1.5} aria-hidden="true" /> Save code
                </a>
                <a href={guestPath} target="_blank" rel="noreferrer" className="btn-outline">
                  Guest page <ExternalLink size={16} strokeWidth={1.5} aria-label="(opens in a new tab)" />
                </a>
              </div>
            </div>
          </section>
        )}

        <dl className="card divide-y divide-border self-start">
          {facts.map(([label, value]) => (
            <div key={label} className="flex justify-between gap-4 py-3 first:pt-0 last:pb-0">
              <dt className="text-text-muted">{label}</dt>
              <dd className="font-semibold">{value}</dd>
            </div>
          ))}
        </dl>
      </div>

      <section aria-labelledby="photos" className="mt-10">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <h2 id="photos" className="text-xl font-semibold">
            Photos
          </h2>
          {event.allow_downloads && sheet.total > 0 && (
            <button onClick={download} disabled={zipping} className="btn-outline">
              <Download size={20} strokeWidth={1.5} aria-hidden="true" /> {zipping ? 'Preparing the ZIP' : 'Download all'}
            </button>
          )}
        </div>
        {sheet.photos.length > 0 ? (
          <ContactSheet photos={sheet.photos} numbers={sheet.numbers} allowDownload={event.allow_downloads} />
        ) : sheet.error ? (
          <LoadError what="the photos" message={sheet.error} onRetry={sheet.reload} />
        ) : sheet.loading ? (
          <Loading what="photos" />
        ) : (
          <p className="rounded-sm bg-film px-5 py-12 text-center text-surface">The sheet is still empty.</p>
        )}
        {sheet.hasMore && (
          <button onClick={sheet.loadMore} disabled={sheet.loading} className="btn-outline mt-4 w-full">
            {sheet.loading ? 'Loading' : 'Show more photos'}
          </button>
        )}
      </section>

      {active && (
        <section aria-labelledby="close" className="mt-10 border-t border-border pt-6">
          <h2 id="close" className="text-lg font-semibold">
            Close the event
          </h2>
          <p className="mb-4 mt-1 max-w-prose text-text-muted">
            Guests can no longer open the gallery or add photos. You keep access here. It cannot be opened again.
          </p>
          <button onClick={close} className="btn-danger">
            Close event
          </button>
        </section>
      )}
    </div>
  )
}
