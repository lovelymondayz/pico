/** Pico's mark: a contact sheet of four frames, the last one circled. */
export default function Mark({ size = 32 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 32 32" aria-hidden="true" className="shrink-0">
      <rect width="32" height="32" rx="7" className="fill-primary" />
      <g className="fill-surface">
        <rect x="6" y="6" width="9" height="9" rx="1" />
        <rect x="17" y="6" width="9" height="9" rx="1" />
        <rect x="6" y="17" width="9" height="9" rx="1" />
      </g>
      <circle cx="21.5" cy="21.5" r="3.9" fill="none" strokeWidth="2.2" className="stroke-surface" />
    </svg>
  )
}
