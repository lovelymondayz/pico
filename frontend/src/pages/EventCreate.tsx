import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { createEvent } from '../services/api'
import { FormError } from '../components/States'
import { messageOf } from '../lib/format'

export default function EventCreate() {
  const [form, setForm] = useState({
    name: '',
    description: '',
    start_date: '',
    end_date: '',
    total_photo_limit: 100,
    guest_photo_limit: 20,
    allow_downloads: true,
  })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()
  const set = (patch: Partial<typeof form>) => setForm({ ...form, ...patch })

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      const res = await createEvent({
        ...form,
        start_date: form.start_date || undefined,
        end_date: form.end_date || undefined,
      })
      navigate(`/events/${res.event.id}`)
    } catch (err) {
      setError(messageOf(err, 'The event was not created. Try again.'))
      setLoading(false)
    }
  }

  const today = new Date().toLocaleDateString('en-CA')

  return (
    <div className="mx-auto max-w-2xl">
      <h1 className="text-3xl font-semibold">New event</h1>
      <p className="mt-1 text-text-muted">You get the QR code and the guest link right after this.</p>

      <form onSubmit={handleSubmit} className="mt-6 space-y-8">
        {error && <FormError>{error}</FormError>}

        <fieldset className="space-y-5">
          <legend className="sr-only">What guests see</legend>
          <div>
            <label htmlFor="name" className="label">Name</label>
            <input id="name" className="input" required maxLength={255} value={form.name} onChange={(e) => set({ name: e.target.value })} />
          </div>
          <div>
            <label htmlFor="description" className="label">Note for guests (optional)</label>
            <textarea id="description" rows={3} className="input" value={form.description} onChange={(e) => set({ description: e.target.value })} />
          </div>
          <div className="grid gap-5 sm:grid-cols-2">
            <div>
              <label htmlFor="start" className="label">First day</label>
              <input id="start" type="date" min={today} className="input" value={form.start_date} onChange={(e) => set({ start_date: e.target.value })} />
            </div>
            <div>
              <label htmlFor="end" className="label">Last day</label>
              <input id="end" type="date" min={form.start_date || today} className="input" value={form.end_date} onChange={(e) => set({ end_date: e.target.value })} />
            </div>
          </div>
          <p className="text-sm text-text-muted">Leave the dates empty for one week from today. The event stays open until you close it.</p>
        </fieldset>

        <fieldset className="space-y-5 border-t border-border pt-6">
          <legend className="sr-only">Limits</legend>
          <div className="grid gap-5 sm:grid-cols-2">
            <div>
              <label htmlFor="per-guest" className="label">Photos per guest</label>
              <input id="per-guest" type="number" min={1} required className="input" value={form.guest_photo_limit || ''} onChange={(e) => set({ guest_photo_limit: Number(e.target.value) })} />
            </div>
            <div>
              <label htmlFor="total" className="label">Photos in total</label>
              <input id="total" type="number" min={1} required className="input" value={form.total_photo_limit || ''} onChange={(e) => set({ total_photo_limit: Number(e.target.value) })} />
            </div>
          </div>
          <label className="flex min-h-11 cursor-pointer items-center gap-3">
            <input
              type="checkbox"
              checked={form.allow_downloads}
              onChange={(e) => set({ allow_downloads: e.target.checked })}
              className="h-5 w-5 rounded-sm border-border-strong text-primary focus:ring-primary"
            />
            Offer downloads, for guests and for you
          </label>
        </fieldset>

        <div className="flex flex-col gap-3 sm:flex-row">
          <button type="submit" disabled={loading} className="btn-primary">
            {loading ? 'Creating' : 'Create event'}
          </button>
          <Link to="/dashboard" className="btn-outline">
            Cancel
          </Link>
        </div>
      </form>
    </div>
  )
}
