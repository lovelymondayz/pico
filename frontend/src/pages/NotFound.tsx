import { Link } from 'react-router-dom'

export default function NotFound() {
  return (
    <main className="mx-auto flex min-h-full max-w-md flex-col items-start justify-center gap-6 px-4">
      <p aria-hidden="true" className="flex gap-2 rounded-sm bg-film p-2 text-3xl font-semibold text-film-mark">
        {['4', '0', '4'].map((n, i) => (
          <span key={i} className="flex h-20 w-20 items-center justify-center bg-film-frame">
            {n}
          </span>
        ))}
      </p>
      <div>
        <h1 className="text-3xl font-semibold">This page does not exist</h1>
        <p className="mt-2 text-text-muted">Looking for an event? Scan the code again, or ask the host for the link.</p>
      </div>
      <Link to="/" className="btn-primary">
        Go to the start page
      </Link>
    </main>
  )
}
