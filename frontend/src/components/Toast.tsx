import { X } from 'lucide-react'
import { useToastStore } from '../stores/toast'

const TONES = {
  success: 'border-success-strong bg-success-subtle',
  error: 'border-danger-strong bg-danger-subtle',
  info: 'border-border-strong bg-surface',
}

/** At the top, so it never covers the upload bar at the bottom of the gallery. */
export default function ToastContainer() {
  const { toasts, removeToast } = useToastStore()

  return (
    <div role="status" aria-live="polite" className="fixed inset-x-4 top-4 z-50 flex flex-col gap-2 sm:left-auto sm:w-80">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={`flex items-center justify-between gap-2 rounded-lg border py-1 pl-4 pr-1 text-sm shadow-md ${TONES[toast.type]}`}
        >
          <span>{toast.message}</span>
          <button onClick={() => removeToast(toast.id)} aria-label="Dismiss" className="icon-btn hover:bg-surface">
            <X size={16} strokeWidth={1.5} aria-hidden="true" />
          </button>
        </div>
      ))}
    </div>
  )
}
