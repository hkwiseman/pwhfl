// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { Plugin } from 'vite'

// The minifier strips comments, so this plugin adds the copyright and license
// notice to the top of every built .js and .css file after minification.
// It carries the Required Notice line from LICENSE and the license's URL.
export const BUNDLE_NOTICE =
  '/*! PWHL Fantasy | Required Notice: Copyright 2026 Harrison Kyle Wiseman ' +
  '(https://github.com/hkwiseman/pwhfl) | License: PolyForm Noncommercial 1.0.0 ' +
  'https://polyformproject.org/licenses/noncommercial/1.0.0 */\n'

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
