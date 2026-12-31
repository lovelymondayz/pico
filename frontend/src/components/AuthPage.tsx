import type { FormEvent, ReactNode } from 'react'
import { Link } from 'react-router-dom'
import Mark from './Mark'
import { FormError } from './States'

interface AuthPageProps {
  title: string
  error: string
  onSubmit: (e: FormEvent) => void
  children: ReactNode
  footer: ReactNode
}

/** Shared frame for sign-in and sign-up. */
export default function AuthPage({ title, error, onSubmit, children, footer }: AuthPageProps) {
  return (
    <main className="mx-auto flex min-h-full max-w-md flex-col px-4 py-6 sm:justify-center">
      <Link to="/" className="mb-8 flex min-h-11 items-center gap-2 self-start text-lg font-semibold">
        <Mark size={32} /> Pico
      </Link>
      <h1 className="text-3xl font-semibold">{title}</h1>
      <form onSubmit={onSubmit} className="mt-6 space-y-5">
        {error && <FormError>{error}</FormError>}
        {children}
      </form>
      <p className="mt-4 text-text-muted">{footer}</p>
    </main>
  )
}
