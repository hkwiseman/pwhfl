// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useId, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes } from 'react'

/*
 * Form controls. Each one renders a real <label> tied to its control, and
 * wires hint and error text with aria-describedby, so screen readers read
 * them when the field is focused. Errors set aria-invalid and always come
 * with text and an icon, never color alone.
 */

type FieldProps = {
  label: string
  hint?: string
  error?: string
}

function describedBy(...ids: (string | false | undefined)[]) {
  const value = ids.filter(Boolean).join(' ')
  return value || undefined
}

function FieldMessages({ hintId, errorId, hint, error }: { hintId: string; errorId: string; hint?: string; error?: string }) {
  return (
    <>
      {error && (
        <p id={errorId} className="field__error">
          <span aria-hidden="true">⚠ </span>
          {error}
        </p>
      )}
      {hint && (
        <p id={hintId} className="field__hint">
          {hint}
        </p>
      )}
    </>
  )
}

export function TextField({
  label,
  hint,
  error,
  id,
  ...input
}: FieldProps & InputHTMLAttributes<HTMLInputElement>) {
  const auto = useId()
  const inputId = id ?? auto
  const hintId = `${inputId}-hint`
  const errorId = `${inputId}-error`
  return (
    <div className={`field${error ? ' field--error' : ''}`}>
      <label htmlFor={inputId}>{label}</label>
      <input
        id={inputId}
        type="text"
        {...input}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(error && errorId, hint && hintId)}
      />
      <FieldMessages hintId={hintId} errorId={errorId} hint={hint} error={error} />
    </div>
  )
}

export function SelectField({
  label,
  hint,
  error,
  id,
  children,
  ...select
}: FieldProps & SelectHTMLAttributes<HTMLSelectElement> & { children: ReactNode }) {
  const auto = useId()
  const selectId = id ?? auto
  const hintId = `${selectId}-hint`
  const errorId = `${selectId}-error`
  return (
    <div className={`field${error ? ' field--error' : ''}`}>
      <label htmlFor={selectId}>{label}</label>
      <select
        id={selectId}
        {...select}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy(error && errorId, hint && hintId)}
      >
        {children}
      </select>
      <FieldMessages hintId={hintId} errorId={errorId} hint={hint} error={error} />
    </div>
  )
}

/**
 * Two to four mutually exclusive options shown side by side. It's a radio
 * group underneath, so arrow keys move between options as screen reader
 * users expect.
 */
export function SegmentedControl<Value extends string>({
  legend,
  name,
  options,
  value,
  onChange,
  hint,
}: {
  legend: string
  name: string
  options: { value: Value; label: string }[]
  value: Value
  onChange: (value: Value) => void
  hint?: string
}) {
  const hintId = useId()
  return (
    <fieldset className="field" aria-describedby={hint ? hintId : undefined}>
      <legend>{legend}</legend>
      <div className="segmented">
        {options.map((option) => (
          <label key={option.value}>
            <input
              type="radio"
              name={name}
              value={option.value}
              checked={value === option.value}
              onChange={() => onChange(option.value)}
            />
            <span>{option.label}</span>
          </label>
        ))}
      </div>
      {hint && (
        <p id={hintId} className="field__hint">
          {hint}
        </p>
      )}
    </fieldset>
  )
}

export function Checkbox({ label, ...input }: { label: string } & InputHTMLAttributes<HTMLInputElement>) {
  return (
    <label className="checkbox">
      <input type="checkbox" {...input} />
      {label}
    </label>
  )
}

/**
 * An on/off setting that takes effect right away, such as notifications.
 * A checkbox with role="switch", so it's announced as "on" or "off".
 */
export function Switch({ label, ...input }: { label: string } & InputHTMLAttributes<HTMLInputElement>) {
  return (
    <label className="switch">
      <span>{label}</span>
      <input type="checkbox" role="switch" {...input} />
      <span className="switch__track" aria-hidden="true" />
    </label>
  )
}

/**
 * Lists every problem at the top of a form after a failed submit, each
 * linking to its field. role="alert" makes screen readers read it at once.
 */
export function ErrorSummary({ errors }: { errors: { fieldId: string; message: string }[] }) {
  if (errors.length === 0) return null
  const count = errors.length === 1 ? '1 problem' : `${errors.length} problems`
  return (
    <div className="error-summary" role="alert">
      <p className="error-summary__title">Fix {count} to continue</p>
      <ul>
        {errors.map((e) => (
          <li key={e.fieldId}>
            <a href={`#${e.fieldId}`}>{e.message}</a>
          </li>
        ))}
      </ul>
    </div>
  )
}
