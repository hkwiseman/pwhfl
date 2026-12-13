// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
//
// Maps a Google sign-in to our identity traits. Only a Google-verified
// email is copied, so nobody can claim someone else's address via Google.
local claims = std.extVar('claims');

{
  identity: {
    traits: {
      [if 'email' in claims && claims.email_verified then 'email' else null]: claims.email,
    },
  },
}
