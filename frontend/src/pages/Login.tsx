import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import AuthPage from '../components/AuthPage'
import { messageOf } from '../lib/format'
import { useAuthStore } from '../stores/auth'

export default function Login() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const login = useAuthStore((s) => s.login)
  const navigate = useNavigate()

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await login(email, password)
      navigate('/dashboard')
    } catch (err) {
      const message = messageOf(err, 'Sign-in failed. Try again.')
      setError(message === 'invalid credentials' ? 'That email and password do not match.' : message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <AuthPage
      title="Sign in"
      error={error}
      onSubmit={handleSubmit}
      footer={
        <>
          New here?{' '}
          <Link to="/register" className="text-link">
            Create an account
          </Link>
        </>
      }
    >
      <div>
        <label htmlFor="email" className="label">Email</label>
        <input id="email" type="email" autoComplete="username" required className="input" value={email} onChange={(e) => setEmail(e.target.value)} />
      </div>
      <div>
        <label htmlFor="password" className="label">Password</label>
        <input id="password" type="password" autoComplete="current-password" required className="input" value={password} onChange={(e) => setPassword(e.target.value)} />
      </div>
      <button type="submit" disabled={loading} className="btn-primary w-full">
        {loading ? 'Signing in' : 'Sign in'}
      </button>
    </AuthPage>
  )
}
