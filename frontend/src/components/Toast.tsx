import { useToastStore } from '../stores/toast'
import { X } from 'lucide-react'

export default function ToastContainer() {
  const { toasts, removeToast } = useToastStore()

  if (toasts.length === 0) return null

  return (
    <div className="fixed bottom-4 right-4 z-50 flex flex-col gap-2">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={`px-4 py-3 rounded-lg shadow-lg text-sm font-medium flex items-center justify-between gap-3 min-w-[280px] animate-in slide-in-from-right ${
            toast.type === 'success'
              ? 'bg-success-subtle border border-success text-text'
              : toast.type === 'error'
              ? 'bg-danger-subtle border border-danger text-text'
              : 'bg-info-subtle border border-info text-text'
          }`}
        >
          <span>{toast.message}</span>
          <button
            onClick={() => removeToast(toast.id)}
            className="text-text-muted hover:text-text"
          >
            <X size={16} strokeWidth={1.5} aria-label="Dismiss" />
          </button>
        </div>
      ))}
    </div>
  )
}
