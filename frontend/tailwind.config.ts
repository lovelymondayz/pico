import type { Config } from 'tailwindcss'

const config: Config = {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      fontFamily: {
        sans: ['Inter Variable', 'Inter', 'system-ui', '-apple-system', 'sans-serif'],
      },
      colors: {
        neutral: {
          0: '#FFFFFF',
          50: '#F8FAFC',
          100: '#F1F5F9',
          200: '#E2E8F0',
          300: '#CBD5E1',
          400: '#94A3B8',
          500: '#64748B',
          600: '#475569',
          700: '#334155',
          800: '#1E293B',
          900: '#0F172A',
        },
        bg: '#F8FAFC',
        surface: '#FFFFFF',
        'surface-alt': '#F1F5F9',
        border: '#E2E8F0',
        'border-strong': '#CBD5E1',
        text: '#1E293B',
        'text-muted': '#64748B',
        'text-subtle': '#94A3B8',
        primary: '#B8410F',
        'primary-hover': '#9C360B',
        'primary-active': '#7F2C09',
        'primary-subtle': '#FCF3EE',
        // The contact sheet: film base, and the orange edge print and pencil marks on it.
        film: '#1F1A17',
        'film-frame': '#3A322D',
        'film-mark': '#F2A071',
        success: '#22C55E',
        'success-strong': '#15803D',
        'success-subtle': '#F0FDF4',
        warning: '#F59E0B',
        'warning-strong': '#B45309',
        'warning-subtle': '#FFFBEB',
        danger: '#EF4444',
        'danger-strong': '#B91C1C',
        'danger-subtle': '#FEF2F2',
        info: '#3B82F6',
        'info-subtle': '#EFF6FF',
      },
      fontSize: {
        headline: ['3rem', { lineHeight: '3.25rem' }],
      },
      borderRadius: {
        sm: '0.375rem',
        md: '0.5rem',
        lg: '0.75rem',
        xl: '1rem',
        full: '9999px',
      },
      boxShadow: {
        sm: '0 1px 2px rgba(15, 23, 42, 0.06)',
        md: '0 2px 8px rgba(15, 23, 42, 0.08), 0 1px 2px rgba(15, 23, 42, 0.04)',
        lg: '0 8px 24px rgba(15, 23, 42, 0.12), 0 2px 6px rgba(15, 23, 42, 0.06)',
      },
      transitionTimingFunction: {
        DEFAULT: 'ease-out',
      },
      transitionDuration: {
        fast: '120ms',
        base: '200ms',
        slow: '320ms',
      },
    },
  },
  plugins: [require('@tailwindcss/forms')],
}

export default config
