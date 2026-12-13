// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Required Notice: Copyright 2026 Harrison Kyle Wiseman (https://github.com/hkwiseman/pwhfl)
// License: PolyForm Noncommercial 1.0.0 https://polyformproject.org/licenses/noncommercial/1.0.0
// (Vite copies this file as is, so it carries the notice itself.)

// Runs before the page paints (see index.html) so a saved light or dark
// choice applies immediately, with no flash of the other mode.
// Mirrors savedTheme() in src/theme/theme.ts.
try {
  var theme = localStorage.getItem('pwhfl-theme')
  if (theme === 'light' || theme === 'dark') {
    document.documentElement.dataset.theme = theme
  }
} catch (e) {
  // Storage unavailable: fall back to the device setting.
}
