import { useId, type ComponentProps, type ReactNode } from 'react'

type Shared = { label: string; error?: string }

const box = (error?: string) =>
  `rounded-lg border bg-surface focus-within:ring-2 focus-within:ring-primary ${error ? 'border-danger' : 'border-line'}`

function useField(label: string, error?: string) {
  const id = useId()
  const errorId = `${id}-error`
  return {
    control: { id, 'aria-invalid': Boolean(error), 'aria-describedby': error ? errorId : undefined },
    label: (
      <label htmlFor={id} className="mb-1.5 block text-[13px]/[18px] font-semibold">
        {label}
      </label>
    ),
    message: error && (
      <p id={errorId} className="mt-1 text-xs text-danger">
        {error}
      </p>
    ),
  }
}

type FieldProps = ComponentProps<'input'> & Shared & { icon?: ReactNode; action?: ReactNode }

export function Field({ label, error, icon, action, ...props }: FieldProps) {
  const field = useField(label, error)
  return (
    <div>
      {field.label}
      <div className={`flex h-11 items-center gap-2 px-3 lg:h-10 ${box(error)}`}>
        {icon}
        <input
          {...field.control}
          className="min-w-0 flex-1 bg-transparent outline-none placeholder:text-muted"
          {...props}
        />
        {action}
      </div>
      {field.message}
    </div>
  )
}

export function SelectField({ label, error, children, ...props }: ComponentProps<'select'> & Shared) {
  const field = useField(label, error)
  return (
    <div>
      {field.label}
      <div className={`h-11 px-2 lg:h-10 ${box(error)}`}>
        <select {...field.control} className="h-full w-full bg-transparent outline-none" {...props}>
          {children}
        </select>
      </div>
      {field.message}
    </div>
  )
}

export function TextAreaField({ label, error, ...props }: ComponentProps<'textarea'> & Shared) {
  const field = useField(label, error)
  return (
    <div>
      {field.label}
      <div className={`px-3 py-2 ${box(error)}`}>
        <textarea {...field.control} rows={3} className="block w-full bg-transparent outline-none" {...props} />
      </div>
      {field.message}
    </div>
  )
}
