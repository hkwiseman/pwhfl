// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { AuthFlowPage } from './AuthFlowPage'

export function SignInPage() {
  return (
    <AuthFlowPage
      kind="login"
      title="Sign in"
      submitLabel="Sign in"
      footer={
        <>
          <p>
            New here? <a href="/sign-up">Create an account</a>
          </p>
          <p>
            <a href="/reset-password">Forgot your password?</a>
          </p>
        </>
      }
    />
  )
}

export function SignUpPage() {
  return (
    <AuthFlowPage
      kind="registration"
      title="Create your account"
      submitLabel="Create account"
      footer={
        <p>
          Already have an account? <a href="/sign-in">Sign in</a>
        </p>
      }
    />
  )
}

/** Where Kratos sends the browser when a flow fails in a way a form can't show. */
export function AuthErrorPage() {
  return (
    <div className="auth-page">
      <h1>Something went wrong</h1>
      <div className="card">
        <div className="card__body">
          <p>We couldn&rsquo;t finish signing you in. The link may have expired.</p>
          <p>
            <a className="btn btn--primary" href="/sign-in">
              Back to sign in
            </a>
          </p>
        </div>
      </div>
    </div>
  )
}

/** Forgot password: Kratos emails a code, and the code signs you in to set a new one. */
export function ResetPasswordPage() {
  return (
    <AuthFlowPage
      kind="recovery"
      title="Reset your password"
      submitLabel={(flow) => (flow.state === 'sent_email' ? 'Continue' : 'Email me a code')}
      footer={
        <p>
          Remembered it? <a href="/sign-in">Sign in</a>
        </p>
      }
    />
  )
}

/** Confirms an email address with the code Kratos sent. */
export function VerifyPage() {
  return (
    <AuthFlowPage
      kind="verification"
      title="Verify your email"
      submitLabel={(flow) => (flow.state === 'sent_email' ? 'Verify email' : 'Email me a code')}
      footer={
        <p>
          <a href="/">Back to the home page</a>
        </p>
      }
    />
  )
}

export { AccountPage } from './AccountPage'
