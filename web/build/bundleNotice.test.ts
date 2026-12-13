// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// @vitest-environment node

import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Rollup } from 'vite'
import { BUNDLE_NOTICE, bundleNotice } from './bundleNotice.ts'

describe('bundleNotice', () => {
  it('puts the license notice at the top of built JS and CSS only', () => {
    const bundle = {
      'index.js': { type: 'chunk', fileName: 'index.js', code: 'var a=1;' },
      'index.css': { type: 'asset', fileName: 'index.css', source: '.a{color:red}' },
      'font.woff2': { type: 'asset', fileName: 'font.woff2', source: new Uint8Array([1, 2]) },
      'logo.svg': { type: 'asset', fileName: 'logo.svg', source: '<svg/>' },
    } as unknown as Rollup.OutputBundle

    const hook = bundleNotice().generateBundle as (o: unknown, b: Rollup.OutputBundle) => void
    hook({}, bundle)

    expect(bundle['index.js']).toMatchObject({ code: BUNDLE_NOTICE + 'var a=1;' })
    expect(bundle['index.css']).toMatchObject({ source: BUNDLE_NOTICE + '.a{color:red}' })
    expect(bundle['font.woff2']).toMatchObject({ source: new Uint8Array([1, 2]) })
    expect(bundle['logo.svg']).toMatchObject({ source: '<svg/>' })
  })

  it('carries the Required Notice from LICENSE and the license URL', () => {
    expect(BUNDLE_NOTICE).toMatch(/^\/\*! .* \*\/\n$/)
    const license = readFileSync(new URL('../../LICENSE', import.meta.url), 'utf8')
    const requiredNotice = license.split('\n')[0]
    expect(requiredNotice).toMatch(/^Required Notice: /)
    expect(BUNDLE_NOTICE).toContain(requiredNotice)
    expect(BUNDLE_NOTICE).toContain(
      'PolyForm Noncommercial 1.0.0 https://polyformproject.org/licenses/noncommercial/1.0.0',
    )
  })
})
