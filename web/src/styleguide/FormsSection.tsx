// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useState, type FormEvent } from 'react'
import { Card } from '../ui/Card'
import { Checkbox, ErrorSummary, SegmentedControl, SelectField, Switch, TextField } from '../ui/forms'

/** Example forms. Nothing here is sent anywhere. */
export function FormsSection() {
  const [name, setName] = useState('')
  const [scoring, setScoring] = useState<'average' | 'total'>('average')
  const [submitted, setSubmitted] = useState(false)
  const [created, setCreated] = useState(false)

  const nameError = submitted && name.trim() === '' ? 'Enter a league name.' : undefined
  const errors = nameError ? [{ fieldId: 'league-name', message: 'League name is required' }] : []

  function submit(event: FormEvent) {
    event.preventDefault()
    setSubmitted(true)
    setCreated(name.trim() !== '')
  }

  return (
    <>
      <h2 id="forms">Forms</h2>
      <p>Press &ldquo;Create league&rdquo; with the name empty to see the error states.</p>
      <div className="form-grid">
        <Card title="Create a league">
          <form onSubmit={submit} noValidate>
            <ErrorSummary errors={errors} />
            {created && (
              <p role="status" className="gain">
                Example only: &ldquo;{name.trim()}&rdquo; would be created here.
              </p>
            )}
            <TextField
              id="league-name"
              label="League name"
              hint="Shown to everyone you invite."
              value={name}
              onChange={(e) => {
                setName(e.target.value)
                setCreated(false)
              }}
              error={nameError}
              required
              autoComplete="off"
            />
            <SelectField label="Teams" defaultValue="8">
              {[6, 8, 10, 12].map((n) => (
                <option key={n} value={n}>
                  {n}
                </option>
              ))}
            </SelectField>
            <SegmentedControl
              legend="Matchup scoring"
              name="scoring"
              value={scoring}
              onChange={setScoring}
              options={[
                { value: 'average', label: 'Avg points per game' },
                { value: 'total', label: 'Total points' },
              ]}
              hint="Average evens out weeks where teams play different numbers of games."
            />
            <fieldset className="field">
              <legend>Roster</legend>
              <Checkbox label="Include goalies" defaultChecked />
              <Checkbox label="Allow an injured reserve slot" />
            </fieldset>
            <Switch label="Public league (anyone can find it)" />
            <Switch label="Live score notifications" defaultChecked />
            <div className="btn-row">
              <button type="submit" className="btn btn--primary">
                Create league
              </button>
              <button type="reset" className="btn btn--secondary" onClick={() => { setName(''); setScoring('average'); setSubmitted(false); setCreated(false) }}>
                Cancel
              </button>
            </div>
          </form>
        </Card>

        <Card title="Sign in">
          <form onSubmit={(e) => e.preventDefault()}>
            {/* Placeholders: real Google and Apple buttons must follow their brand rules. */}
            <button type="button" className="btn btn--secondary btn--block">
              Continue with Google
            </button>
            <button type="button" className="btn btn--secondary btn--block" style={{ marginTop: 'var(--space-3)' }}>
              Continue with Apple
            </button>
            <p className="divider">or</p>
            <TextField label="Email" type="email" autoComplete="email" />
            <TextField label="Password" type="password" autoComplete="current-password" />
            <button type="submit" className="btn btn--primary btn--block">
              Sign in
            </button>
            <h3>Buttons</h3>
            <div className="btn-row">
              <button type="button" className="btn btn--primary">
                Primary
              </button>
              <button type="button" className="btn btn--secondary">
                Secondary
              </button>
              <button type="button" className="btn btn--danger">
                Leave league
              </button>
              <button type="button" className="btn btn--primary" disabled>
                Disabled
              </button>
            </div>
          </form>
        </Card>
      </div>
    </>
  )
}
