import type { ComponentProps } from 'react'

const variants = {
  primary: 'bg-primary text-white hover:bg-primary-hover',
  secondary: 'border border-line bg-surface hover:bg-canvas',
  danger: 'bg-danger text-white hover:opacity-90',
  ghost: 'text-primary hover:bg-info-soft',
}

type Props = ComponentProps<'button'> & { variant?: keyof typeof variants }

export function Button({ variant = 'primary', type = 'button', className = '', ...props }: Props) {
  return (
    <button
      type={type}
      className={`inline-flex h-11 items-center justify-center gap-2 rounded-lg px-4 font-semibold transition-colors disabled:opacity-60 lg:h-10 ${variants[variant]} ${className}`}
      {...props}
    />
  )
}
