#!/bin/sh
# Integration checks for yup-tr, run inside a Debian (GNU coreutils) container.
#
# parity INPUT ARGS...   — yup-tr reading stdin must match GNU `tr` byte-for-byte.
set -o errexit -o nounset

fails=0

parity() {
  in=$1
  shift
  ours=$(printf '%s' "$in" | yup-tr "$@" 2>/dev/null || true)
  gnu=$(printf '%s' "$in" | tr "$@" 2>/dev/null || true)
  if [ "$ours" = "$gnu" ]; then
    printf 'ok    parity  tr %s\n' "$*"
  else
    printf 'FAIL  parity  tr %s\n        gnu:  %s\n        ours: %s\n' "$*" "$gnu" "$ours"
    fails=$((fails + 1))
  fi
}

# translate: explicit sets and lower<->upper via ranges.
parity 'abc
' abc xyz
parity 'hello world
' a-z A-Z
parity 'HELLO WORLD
' A-Z a-z

# delete (-d): SET1 alone, removing characters.
parity 'hello world
' -d aeiou
parity 'a1b2c3
' -d 0-9

# squeeze (-s): SET1 alone collapses runs; ranges expand.
parity 'hello   world
' -s ' '
parity 'aaabbbccc
' -s a-z
# squeeze with a translate (SET2 is the squeezed set).
parity 'aabbcc
' -s ab xy

# complement (-c) delete: the newline is deleted too.
parity 'abc123 xyz
' -d -c 'a-z'

# complement (-c) translate: the newline is not in SET1, so it is translated.
parity 'Hello World 123
' -c a-z _
parity 'a1b2c3
' -c '0-9' x

if [ "$fails" -ne 0 ]; then
  printf '\n%s check(s) failed\n' "$fails"
  exit 1
fi
printf '\nall checks passed\n'
