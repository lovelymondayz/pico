import { Link } from 'react-router-dom'
import { Camera, FolderDown, QrCode, SquarePen, type LucideIcon } from 'lucide-react'
import Mark from '../components/Mark'

const FRAMES: { icon: LucideIcon; title: string; text: string }[] = [
  { icon: SquarePen, title: 'Make an event', text: 'Give it a name and dates, and set how many photos each guest can add.' },
  { icon: QrCode, title: 'Put up the code', text: 'Print the QR code for the tables, or send the link.' },
  { icon: Camera, title: 'Guests add photos', text: 'They scan, type a name and pick photos. No app, no account.' },
  { icon: FolderDown, title: 'Take them home', text: 'Download everything as one ZIP file, then close the event.' },
]

const FACTS = [
  ['Who can see the photos', 'Anyone who has the link or the code. Pico does not list events publicly.'],
  ['What guests can add', 'JPEG, PNG and WebP photos, up to the number you set per guest.'],
  ['How photos are stored', 'Resized to at most 1200 pixels wide, so keep your originals for large prints.'],
  ['When it ends', 'You close the event yourself. After that the guest page no longer opens.'],
]

export default function Home() {
  return (
    <div className="min-h-full bg-surface">
      <header className="mx-auto flex max-w-6xl items-center justify-between px-4 py-3 md:px-8">
        <span className="flex items-center gap-2 text-lg font-semibold">
          <Mark size={32} /> Pico
        </span>
        <Link to="/login" className="btn text-text hover:bg-surface-alt">
          Sign in
        </Link>
      </header>

      <main>
        <section className="mx-auto max-w-6xl px-4 pb-10 pt-8 md:px-8 md:pb-14 md:pt-16">
          <h1 className="max-w-3xl text-4xl font-semibold md:text-headline">Every guest took photos. Get them all in one place.</h1>
          <p className="mt-5 max-w-prose text-lg text-text-muted">
            Pico gives your event a shared gallery. Guests scan a code and add their photos from their own phone.
          </p>
          <Link to="/register" className="btn-primary mt-8 w-full sm:w-auto">
            Create an event
          </Link>
        </section>

        <section aria-labelledby="how" className="on-film bg-film text-surface">
          <div className="mx-auto max-w-6xl px-4 py-10 md:px-8 md:py-14">
            <h2 id="how" className="text-2xl font-semibold">
              From the first scan to the last photo
            </h2>
            <ol className="mt-6 grid gap-x-3 gap-y-5 sm:grid-cols-2 lg:grid-cols-4">
              {FRAMES.map(({ icon: Icon, title, text }, i) => (
                <li key={title}>
                  <div className="flex h-full flex-col gap-4 bg-film-frame p-5">
                    <Icon size={32} strokeWidth={1.5} aria-hidden="true" className="text-film-mark" />
                    <div>
                      <h3 className="text-lg font-semibold">{title}</h3>
                      <p className="mt-1">{text}</p>
                    </div>
                    <p aria-hidden="true" className="mt-auto text-sm text-film-mark">
                      {i + 1}
                    </p>
                  </div>
                </li>
              ))}
            </ol>
          </div>
        </section>

        <section aria-labelledby="facts" className="mx-auto max-w-6xl px-4 py-12 md:px-8 md:py-16">
          <h2 id="facts" className="text-2xl font-semibold">
            Good to know before you invite people
          </h2>
          <dl className="mt-6 divide-y divide-border border-y border-border">
            {FACTS.map(([term, text]) => (
              <div key={term} className="gap-8 py-4 md:flex">
                <dt className="font-semibold md:w-72 md:shrink-0">{term}</dt>
                <dd className="mt-1 max-w-prose text-text-muted md:mt-0">{text}</dd>
              </div>
            ))}
          </dl>
        </section>
      </main>

      <footer className="border-t border-border">
        <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-4 text-sm text-text-muted md:px-8">
          <p>Pico, shared event photos</p>
          <a href="https://github.com/lovelymondayz/pico" className="inline-flex min-h-11 items-center hover:text-text hover:underline">
            Source on GitHub
          </a>
        </div>
      </footer>
    </div>
  )
}
