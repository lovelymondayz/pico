import { useState, useEffect } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useToastStore } from '../stores/toast'
import { getEventByID, listPhotos, closeEvent, downloadPhotos } from '../services/api'

export default function EventDetail() {
  const { id } = useParams<{ id: string }>()
  const [event, setEvent] = useState<any>(null)
  const [photos, setPhotos] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [showQR, setShowQR] = useState(true)

  useEffect(() => {
    if (id) loadData()
  }, [id])

  const loadData = async () => {
    try {
      const eventRes = await getEventByID(id!)
      const ev = eventRes.event || eventRes
      setEvent(ev)
      const photosRes = await listPhotos(ev.slug)
      setPhotos(photosRes.photos || [])
    } catch (err: any) {
      setError(err.message || 'Failed to load event')
    } finally {
      setLoading(false)
    }
  }

  const handleQR = () => {
    setShowQR(prev => !prev)
  }

  const handleClose = async () => {
    if (!confirm('Are you sure you want to close this event? This cannot be undone.')) return
    try {
      await closeEvent(event.id)
      window.location.href = '/dashboard'
    } catch (err: any) {
      useToastStore.getState().addToast(err.message || 'Failed to close event', 'error')
    }
  }

  const handleDownload = async () => {
    try {
      const res = await downloadPhotos(event.id)
      if (res.photos && res.photos.length > 0) {
        res.photos.forEach((p: any, i: number) => {
          setTimeout(() => {
            const a = document.createElement('a')
            a.href = p.url
            a.download = p.filename
            a.target = '_blank'
            document.body.appendChild(a)
            a.click()
            document.body.removeChild(a)
          }, i * 500)
        })
      }
    } catch (err: any) {
      useToastStore.getState().addToast(err.message || 'Failed to download photos', 'error')
    }
  }

  if (loading) return <div className="flex items-center justify-center h-64"><div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div></div>

  if (error) return (
    <div className="max-w-2xl mx-auto">
      <div className="p-4 bg-danger-subtle border border-danger rounded-lg text-danger">
        {/not found/i.test(error) ? "This event doesn't exist or was removed. Check the link, or pick an event from your dashboard." : error}
      </div>
      <Link to="/dashboard" className="inline-block mt-4 text-primary underline">Back to dashboard</Link>
    </div>
  )

  if (!event) return <div className="text-center py-20"><p className="text-text-muted">Event not found</p></div>

  return (
    <div className="space-y-8">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold text-text">{event.name}</h1>
          <p className="text-text-muted">{event.description || 'No description'}</p>
          <p className="text-sm text-text-subtle mt-1">
            {new Date(event.start_date).toLocaleDateString()} — {new Date(event.end_date).toLocaleDateString()}
          </p>
        </div>
        <div className="flex gap-3">
          <Link to="/dashboard" className="px-4 py-2 bg-surface border border-border text-text rounded-lg text-sm font-medium hover:bg-surface-alt transition-colors">
            ← Back
          </Link>
        </div>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-4 gap-4">
        <div className="bg-surface rounded-xl border border-border p-6">
          <p className="text-sm font-medium text-text-muted">Photos</p>
          <p className="mt-2 text-3xl font-semibold text-text">{photos.length} / {event.total_photo_limit}</p>
        </div>
        <div className="bg-surface rounded-xl border border-border p-6">
          <p className="text-sm font-medium text-text-muted">Guest Limit</p>
          <p className="mt-2 text-3xl font-semibold text-primary">{event.guest_photo_limit}</p>
        </div>
        <div className="bg-surface rounded-xl border border-border p-6">
          <p className="text-sm font-medium text-text-muted">Downloads</p>
          <p className="mt-2 text-3xl font-semibold text-text">{event.allow_downloads ? 'Enabled' : 'Disabled'}</p>
        </div>
        <div className="bg-surface rounded-xl border border-border p-6">
          <p className="text-sm font-medium text-text-muted">Status</p>
          <p className={`mt-2 text-3xl font-semibold ${event.status === 'active' ? 'text-success' : 'text-text-subtle'}`}>{event.status}</p>
        </div>
      </div>

      <div className="bg-surface rounded-xl border border-border p-6">
        <h2 className="text-lg font-semibold text-text mb-4">Event Actions</h2>
        <div className="flex flex-wrap gap-3">
          <button onClick={handleQR} className="px-6 py-3 bg-primary text-text rounded-full font-medium hover:bg-primary-hover transition-colors">
            Show QR Code
          </button>
          <a href={`/e/${event.slug}`} target="_blank" className="px-6 py-3 bg-surface border border-border text-text rounded-full font-medium hover:bg-surface-alt transition-colors">
            Open Guest Page
          </a>
          {event.allow_downloads && (
            <button onClick={handleDownload} className="px-6 py-3 bg-success text-text rounded-full font-medium hover:bg-success transition-colors">
              Download All ({photos.length})
            </button>
          )}
          <button onClick={handleClose} className="px-6 py-3 bg-danger-subtle border border-danger text-text rounded-full font-medium hover:bg-danger transition-colors">
            Close Event
          </button>
        </div>

        {showQR && (
          <div className="mt-6 p-4 bg-surface-alt rounded-lg">
            <p className="text-sm text-text-muted mb-3">Share this QR code with guests:</p>
            <img src={`/api/v1/business/events/${event.id}/qr`} alt="Event QR Code" className="w-48 h-48 border border-border rounded-lg" />
            <p className="text-xs text-text-subtle mt-2">Or share this link: <a href={`/e/${event.slug}`} className="text-primary hover:underline">{`${window.location.origin}/e/${event.slug}`}</a></p>
          </div>
        )}
      </div>

      <div className="bg-surface rounded-xl border border-border p-6">
        <h2 className="text-lg font-semibold text-text mb-4">Photos ({photos.length})</h2>
        {photos.length > 0 ? (
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
            {photos.map((photo) => (
              <div key={photo.id} className="aspect-square rounded-lg overflow-hidden bg-surface-alt">
                <img src={photo.thumbnail_url || photo.url} alt={photo.original_filename} className="w-full h-full object-cover" loading="lazy" />
              </div>
            ))}
          </div>
        ) : (
          <p className="text-text-muted text-center py-8">No photos yet</p>
        )}
      </div>
    </div>
  )
}
