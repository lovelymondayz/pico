import type { ReactNode } from 'react'

export function Loading({ what }: { what: string }) {
  return (
    <div role="status" className="space-y-3">
      <span className="sr-only">Loading {what}</span>
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-20 animate-pulse rounded-lg bg-border" />
      ))}
    </div>
  )
}

export function LoadError({ what, message, onRetry }: { what: string; message: string; onRetry: () => void }) {
  return (
    <div role="alert" className="card border-danger-strong">
      <h2 className="font-semibold">Could not load {what}</h2>
      <p className="mt-1 text-text-muted">{message}</p>
      <button onClick={onRetry} className="btn-outline mt-4">
        Try again
      </button>
    </div>
  )
}

export function FormError({ children }: { children: ReactNode }) {
  return (
    <p role="alert" className="rounded-md border border-danger-strong bg-danger-subtle p-3 text-sm text-danger-strong">
      {children}
    </p>
  )
}

export function EventStatus({ status }: { status: string }) {
  const active = status === 'active'
  return (
    <span
      className={`inline-block rounded-sm border px-2 py-0.5 text-xs font-semibold ${
        active ? 'border-success-strong bg-success-subtle text-success-strong' : 'border-border-strong bg-surface text-text-muted'
      }`}
    >
      {active ? 'Open' : 'Closed'}
    </span>
  )
}
