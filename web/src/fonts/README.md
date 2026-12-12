# Lato

Lato 2.015 by Łukasz Dziedzic, under the SIL Open Font License 1.1 (see
`OFL.txt`). We host the files ourselves so pages never call a third-party
font server.

The `.woff2` files here are trimmed copies of the originals: they keep only
Latin characters (U+0000–00FF plus curly quotes, dashes, bullet, ellipsis,
prime marks and the minus sign) and the OpenType features we use (`kern`,
`liga`, `tnum`, `lnum`, `case`). That cuts each weight from about 640 KB to
about 27 KB.

## Source files

From https://github.com/google/fonts/tree/main/ofl/lato, downloaded 2026-12-12.

| File             | SHA-256                                                            |
| ---------------- | ------------------------------------------------------------------ |
| Lato-Regular.ttf | `d636e4683231f931eda222d588e944d082bfd3bdba02f928bee461c0f185b251` |
| Lato-Medium.ttf  | `d3ac182a6833e005745dd75679fbad081c0b12535df4e93ad8ed57817a31a338` |
| Lato-Bold.ttf    | `8a0aace75d33794eece4b28187bfc1df0bbd2888b5d8a56e01788c8d65d16be1` |
| Lato-Italic.ttf  | `e399c44efe1387100531d26c7e4800c5d12251b890d6654a3098c7c679cb1786` |

## How the trimmed files were made

With fontTools 4.55 (`pip install fonttools==4.55.0 brotli==1.1.0`):

```sh
for pair in Regular:400 Medium:500 Bold:700 Italic:400-italic; do
  src=${pair%%:*}; out=${pair##*:}
  pyftsubset "Lato-$src.ttf" --flavor=woff2 \
    --unicodes="U+0000-00FF,U+0131,U+0152-0153,U+2013-2014,U+2018-201E,U+2022,U+2026,U+2032-2033,U+2212" \
    --layout-features="kern,liga,tnum,lnum,case" \
    --output-file="lato-$out.woff2"
done
```

If a page needs a character outside this set, the browser falls back to the
next font in the stack for that character only.
