import { useCallback, useEffect, useState, type FormEvent } from 'react'
import {
  adminStats,
  deletePlan,
  deleteUser,
  listAllBusinesses,
  listAllUsers,
  listPlans,
  suspendBusiness,
  updatePlan,
  updateUser,
} from '../services/api'
import { LoadError, Loading } from '../components/States'
import { day, messageOf, plural } from '../lib/format'
import { useToastStore } from '../stores/toast'

interface Business {
  id: string
  name: string
  slug: string
  created_at: string
}

interface Plan {
  id: string
  name: string
  price: number
  max_photos: number
  max_events: number
  photos_per_guest: number
  max_storage_mb: number
  features_json?: string
}

interface User {
  id: string
  name: string
  email: string
  role: string
  created_at: string
}

interface Stats {
  total_businesses: number
  total_events: number
  total_photos: number
  total_storage_mb: number
  active_plans: number
  recent_uploads?: { date: string; count: number }[]
  top_events?: { event_id: string; event_name: string; photo_count: number; business_name: string }[]
}

type Tab = 'businesses' | 'users' | 'plans' | 'activity'

const LIST = 'divide-y divide-border rounded-lg border border-border bg-surface'

export default function Admin() {
  const [tab, setTab] = useState<Tab>('businesses')
  const [businesses, setBusinesses] = useState<Business[]>([])
  const [users, setUsers] = useState<User[]>([])
  const [plans, setPlans] = useState<Plan[]>([])
  const [stats, setStats] = useState<Stats | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const addToast = useToastStore((s) => s.addToast)

  const load = useCallback(async () => {
    setError('')
    try {
      const [b, s, p, u] = await Promise.all([listAllBusinesses(), adminStats(), listPlans(), listAllUsers()])
      setBusinesses(b.businesses || [])
      setStats(s.stats || null)
      setPlans(p.plans || [])
      setUsers(u.users || [])
    } catch (err) {
      setError(messageOf(err, 'The server did not answer.'))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    load()
  }, [load])

  /** Runs one change, reports the result and returns whether it worked. */
  const run = async (action: () => Promise<unknown>, done: string) => {
    try {
      await action()
      addToast(done, 'success')
      return true
    } catch (err) {
      addToast(messageOf(err, 'That did not work. Try again.'), 'error')
      return false
    }
  }

  const setSuspended = async (b: Business, suspended: boolean) => {
    if (suspended && !confirm(`Suspend the subscription of ${b.name}?`)) return
    await run(() => suspendBusiness(b.id, suspended), `${b.name} ${suspended ? 'suspended' : 'reactivated'}`)
  }

  if (loading) return <Loading what="the admin data" />
  if (error) return <LoadError what="the admin data" message={error} onRetry={load} />

  const tabs: [Tab, string][] = [
    ['businesses', `Businesses (${businesses.length})`],
    ['users', `Users (${users.length})`],
    ['plans', `Plans (${plans.length})`],
    ['activity', 'Activity'],
  ]
  const busiest = Math.max(1, ...(stats?.recent_uploads || []).map((u) => u.count))

  return (
    <div>
      <h1 className="text-3xl font-semibold">Admin</h1>
      {stats && (
        <p className="mt-1 max-w-prose text-text-muted">
          {plural(stats.total_businesses, 'business', 'businesses')}, {plural(stats.total_events, 'event')},{' '}
          {plural(stats.total_photos, 'photo')} using {stats.total_storage_mb.toFixed(1)} MB.
        </p>
      )}

      <div role="group" aria-label="Section" className="mb-6 mt-6 grid grid-cols-2 gap-1 rounded-md border border-border-strong bg-surface sm:inline-grid sm:grid-cols-4">
        {tabs.map(([key, label]) => (
          <button
            key={key}
            onClick={() => setTab(key)}
            aria-pressed={tab === key}
            className={`min-h-11 rounded-md px-4 font-semibold transition-colors duration-fast ${
              tab === key ? 'bg-text text-surface' : 'text-text-muted hover:text-text'
            }`}
          >
            {label}
          </button>
        ))}
      </div>

      {tab === 'businesses' && (
        <ul className={LIST}>
          {businesses.map((b) => (
            <li key={b.id} className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center">
              <div className="min-w-0 flex-1">
                <p className="break-words font-semibold">{b.name}</p>
                <p className="break-all text-sm text-text-muted">
                  {b.slug}, since {day(b.created_at)}
                </p>
              </div>
              {/* The API does not return the current state, so both actions stay available. */}
              <div className="flex gap-2">
                <button onClick={() => setSuspended(b, false)} className="btn-outline flex-1">
                  Reactivate
                </button>
                <button onClick={() => setSuspended(b, true)} className="btn-danger flex-1">
                  Suspend
                </button>
              </div>
            </li>
          ))}
          {businesses.length === 0 && <li className="p-4 text-text-muted">No businesses yet.</li>}
        </ul>
      )}

      {tab === 'users' && (
        <ul className={LIST}>
          {users.map((user) => (
            <UserRow
              key={user.id}
              user={user}
              onSave={async (data) => {
                const ok = await run(() => updateUser(user.id, data), 'User saved')
                if (ok) setUsers((all) => all.map((u) => (u.id === user.id ? { ...u, ...data } : u)))
                return ok
              }}
              onDelete={async () => {
                if (!confirm(`Delete ${user.name}? This cannot be undone.`)) return
                if (await run(() => deleteUser(user.id), 'User deleted')) setUsers((all) => all.filter((u) => u.id !== user.id))
              }}
            />
          ))}
          {users.length === 0 && <li className="p-4 text-text-muted">No users yet.</li>}
        </ul>
      )}

      {tab === 'plans' && (
        <ul className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {plans.map((plan) => (
            <PlanCard
              key={plan.id}
              plan={plan}
              onSave={async (next) => {
                // An empty string is not valid JSON for the database column.
                const ok = await run(() => updatePlan(plan.id, { ...next, features_json: plan.features_json || '{}' }), 'Plan saved')
                if (ok) setPlans((all) => all.map((p) => (p.id === plan.id ? next : p)))
                return ok
              }}
              onDelete={async () => {
                if (!confirm(`Delete the plan ${plan.name}?`)) return
                if (await run(() => deletePlan(plan.id), 'Plan deleted')) setPlans((all) => all.filter((p) => p.id !== plan.id))
              }}
            />
          ))}
          {plans.length === 0 && <li className="text-text-muted">No plans yet.</li>}
        </ul>
      )}

      {tab === 'activity' && (
        <div className="grid gap-8 lg:grid-cols-2">
          <section>
            <h2 className="text-xl font-semibold">Uploads, last 7 days</h2>
            {stats?.recent_uploads?.length ? (
              <ul className="mt-3 space-y-2">
                {stats.recent_uploads.map((u) => (
                  <li key={u.date} className="flex items-center gap-3">
                    <span className="w-28 shrink-0 text-sm text-text-muted">{day(u.date)}</span>
                    <span className="flex-1" aria-hidden="true">
                      <span className="block h-4 bg-primary" style={{ width: `${(u.count / busiest) * 100}%` }} />
                    </span>
                    <span className="w-10 text-right font-semibold">{u.count}</span>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="mt-2 text-text-muted">No uploads in the last 7 days.</p>
            )}
          </section>
          <section>
            <h2 className="text-xl font-semibold">Events with the most photos</h2>
            {stats?.top_events?.length ? (
              <ol className={`mt-3 ${LIST}`}>
                {stats.top_events.map((e) => (
                  <li key={e.event_id} className="flex items-center justify-between gap-4 p-4">
                    <div className="min-w-0">
                      <p className="break-words font-semibold">{e.event_name}</p>
                      <p className="text-sm text-text-muted">{e.business_name}</p>
                    </div>
                    <span className="text-2xl font-semibold">{e.photo_count}</span>
                  </li>
                ))}
              </ol>
            ) : (
              <p className="mt-2 text-text-muted">No events yet.</p>
            )}
          </section>
        </div>
      )}
    </div>
  )
}

type UserData = { name: string; email: string; role: string }

function UserRow({ user, onSave, onDelete }: { user: User; onSave: (data: UserData) => Promise<boolean>; onDelete: () => void }) {
  const [editing, setEditing] = useState(false)
  const [form, setForm] = useState<UserData>({ name: user.name, email: user.email, role: user.role })

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (await onSave(form)) setEditing(false)
  }

  if (editing) {
    return (
      <li className="p-4">
        <form onSubmit={submit} className="grid gap-4 sm:grid-cols-3">
          <div>
            <label htmlFor={`name-${user.id}`} className="label">Name</label>
            <input id={`name-${user.id}`} required className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </div>
          <div>
            <label htmlFor={`email-${user.id}`} className="label">Email</label>
            <input id={`email-${user.id}`} type="email" required className="input" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
          </div>
          <div>
            <label htmlFor={`role-${user.id}`} className="label">Role</label>
            <select id={`role-${user.id}`} className="input" value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })}>
              <option value="business">Business</option>
              <option value="admin">Admin</option>
            </select>
          </div>
          <div className="flex gap-2 sm:col-span-3">
            <button type="submit" className="btn-primary">Save</button>
            <button type="button" onClick={() => setEditing(false)} className="btn-outline">Cancel</button>
          </div>
        </form>
      </li>
    )
  }

  return (
    <li className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center">
      <div className="min-w-0 flex-1">
        <p className="break-words font-semibold">
          {user.name}
          {user.role === 'admin' && <span className="ml-2 text-sm text-primary">Admin</span>}
        </p>
        <p className="break-all text-sm text-text-muted">{user.email}</p>
        <p className="text-sm text-text-muted">Since {day(user.created_at)}</p>
      </div>
      <div className="flex gap-2">
        <button onClick={() => setEditing(true)} aria-label={`Edit ${user.name}`} className="btn-outline flex-1">Edit</button>
        <button onClick={onDelete} aria-label={`Delete ${user.name}`} className="btn-danger flex-1">Delete</button>
      </div>
    </li>
  )
}

const LIMITS = [
  { key: 'price', label: 'Price per month', step: '0.01' },
  { key: 'max_photos', label: 'Photos', step: '1' },
  { key: 'max_events', label: 'Events', step: '1' },
  { key: 'photos_per_guest', label: 'Photos per guest', step: '1' },
  { key: 'max_storage_mb', label: 'Storage (MB)', step: '1' },
] as const

function PlanCard({ plan, onSave, onDelete }: { plan: Plan; onSave: (plan: Plan) => Promise<boolean>; onDelete: () => void }) {
  const [editing, setEditing] = useState(false)
  const [form, setForm] = useState(plan)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    if (await onSave(form)) setEditing(false)
  }

  if (editing) {
    return (
      <li className="card">
        <form onSubmit={submit} className="space-y-4">
          <div>
            <label htmlFor={`plan-${plan.id}`} className="label">Name</label>
            <input id={`plan-${plan.id}`} required className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </div>
          {LIMITS.map(({ key, label, step }) => (
            <div key={key}>
              <label htmlFor={`${key}-${plan.id}`} className="label">{label}</label>
              <input id={`${key}-${plan.id}`} type="number" min={0} step={step} required className="input" value={form[key]} onChange={(e) => setForm({ ...form, [key]: Number(e.target.value) })} />
            </div>
          ))}
          <div className="flex gap-2">
            <button type="submit" className="btn-primary flex-1">Save</button>
            <button type="button" onClick={() => setEditing(false)} className="btn-outline flex-1">Cancel</button>
          </div>
        </form>
      </li>
    )
  }

  return (
    <li className="card flex flex-col">
      <h2 className="text-lg font-semibold">{plan.name}</h2>
      <p className="mt-1 text-2xl font-semibold">
        ${plan.price} <span className="text-sm font-normal text-text-muted">per month</span>
      </p>
      <dl className="mb-5 mt-4 divide-y divide-border">
        {LIMITS.slice(1).map(({ key, label }) => (
          <div key={key} className="flex justify-between gap-4 py-2">
            <dt className="text-text-muted">{label}</dt>
            <dd className="font-semibold">{plan[key].toLocaleString()}</dd>
          </div>
        ))}
      </dl>
      <div className="mt-auto flex gap-2">
        <button
          onClick={() => {
            setForm(plan)
            setEditing(true)
          }}
          aria-label={`Edit ${plan.name}`}
          className="btn-outline flex-1"
        >
          Edit
        </button>
        <button onClick={onDelete} aria-label={`Delete ${plan.name}`} className="btn-danger flex-1">Delete</button>
      </div>
    </li>
  )
}
