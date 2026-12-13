// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { Plugin } from 'vite'

// The minifier strips comments, so this plugin adds the copyright and license
// notice to the top of every built .js and .css file after minification.
export const BUNDLE_NOTICE =
  '/*! PWHL Fantasy | Copyright 2026 Harrison Kyle Wiseman | ' +
  'PolyForm Noncommercial 1.0.0 | https://github.com/hkwiseman/pwhfl */\n'

export function bundleNotice(): Plugin {
  return {
    name: 'pwhfl-bundle-notice',
    apply: 'build',
    enforce: 'post',
    generateBundle(_options, bundle) {
      for (const file of Object.values(bundle)) {
        if (file.type === 'chunk') {
          file.code = BUNDLE_NOTICE + file.code
        } else if (file.fileName.endsWith('.css') && typeof file.source === 'string') {
          file.source = BUNDLE_NOTICE + file.source
        }
      }
    },
  }
}
