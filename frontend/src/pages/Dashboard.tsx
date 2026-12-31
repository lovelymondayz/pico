import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { Plus } from 'lucide-react'
import { businessStats, getBusinessEvents, type PicoEvent } from '../services/api'
import { EventStatus, LoadError, Loading } from '../components/States'
import { dayRange, messageOf, plural } from '../lib/format'

interface Stats {
  total_photos: number
  remaining_photos: number
  total_guests: number
}

export default function Dashboard() {
  const [events, setEvents] = useState<PicoEvent[]>([])
  const [stats, setStats] = useState<Stats | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    setError('')
    try {
      const [eventsRes, statsRes] = await Promise.all([getBusinessEvents(), businessStats()])
      setEvents(eventsRes.events || [])
      setStats(statsRes.stats || null)
    } catch (err) {
      const message = messageOf(err, 'The server did not answer.')
      setError(message === 'business not found' ? 'This account has no business, so it has no events of its own.' : message)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    load()
  }, [load])

  return (
    <div>
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-3xl font-semibold">Your events</h1>
          {stats && (
            <p className="mt-1 text-text-muted">
              {plural(stats.total_photos, 'photo')} from {plural(stats.total_guests, 'guest')}. Your plan has room for{' '}
              {stats.remaining_photos.toLocaleString()} more.
            </p>
          )}
        </div>
        <Link to="/events/new" className="btn-primary w-full sm:w-auto">
          <Plus size={20} strokeWidth={1.5} aria-hidden="true" /> New event
        </Link>
      </div>

      <div className="mt-6 md:mt-8">
        {loading ? (
          <Loading what="your events" />
        ) : error ? (
          <LoadError what="your events" message={error} onRetry={load} />
        ) : events.length === 0 ? (
          <div className="card">
            <h2 className="text-lg font-semibold">No events yet</h2>
            <p className="mt-1 text-text-muted">Create one, then put its QR code where your guests can see it.</p>
          </div>
        ) : (
          <ul className="grid gap-4 md:grid-cols-2">
            {events.map((event) => (
              <li key={event.id}>
                <Link
                  to={`/events/${event.id}`}
                  className="flex h-full items-stretch overflow-hidden rounded-lg border border-border bg-surface transition-colors duration-fast hover:border-primary"
                >
                  <span className="flex w-24 shrink-0 flex-col items-center justify-center bg-film p-3 text-film-mark">
                    <span className="text-3xl font-semibold">{event.photo_count}</span>
                    <span className="text-xs">of {event.total_photo_limit}</span>
                    <span className="sr-only"> photos</span>
                  </span>
                  <span className="min-w-0 flex-1 p-4">
                    <span className="block break-words text-lg font-semibold">{event.name}</span>
                    <span className="mb-2 mt-1 block text-sm text-text-muted">{dayRange(event.start_date, event.end_date)}</span>
                    <EventStatus status={event.status} />
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}
