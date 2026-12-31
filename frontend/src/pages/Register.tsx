import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import AuthPage from '../components/AuthPage'
import { messageOf } from '../lib/format'
import { useAuthStore } from '../stores/auth'

const FIELDS = [
  { key: 'name', label: 'Your name', type: 'text', autoComplete: 'name' },
  { key: 'businessName', label: 'Business or host name', type: 'text', autoComplete: 'organization' },
  { key: 'email', label: 'Email', type: 'email', autoComplete: 'email' },
  { key: 'password', label: 'Password, at least 6 characters', type: 'password', autoComplete: 'new-password' },
] as const

export default function Register() {
  const [form, setForm] = useState({ name: '', businessName: '', email: '', password: '' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const register = useAuthStore((s) => s.register)
  const navigate = useNavigate()

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await register(form.email, form.password, form.name, form.businessName)
      navigate('/dashboard')
    } catch (err) {
      setError(messageOf(err, 'The account was not created. Try again.'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <AuthPage
      title="Create your account"
      error={error}
      onSubmit={handleSubmit}
      footer={
        <>
          Already have an account?{' '}
          <Link to="/login" className="text-link">
            Sign in
          </Link>
        </>
      }
    >
      {FIELDS.map(({ key, label, type, autoComplete }) => (
        <div key={key}>
          <label htmlFor={key} className="label">{label}</label>
          <input
            id={key}
            type={type}
            autoComplete={autoComplete}
            minLength={type === 'password' ? 6 : undefined}
            required
            className="input"
            value={form[key]}
            onChange={(e) => setForm({ ...form, [key]: e.target.value })}
          />
        </div>
      ))}
      <button type="submit" disabled={loading} className="btn-primary w-full">
        {loading ? 'Creating your account' : 'Create account'}
      </button>
    </AuthPage>
  )
}
