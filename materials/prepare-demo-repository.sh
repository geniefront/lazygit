#!/usr/bin/env bash
set -euo pipefail

destination="${1:-$HOME/Documents/GitHub/lazygit-review-demo}"
if [[ -e "$destination" || -L "$destination" ]]; then
  printf 'Choose a new directory: %s\n' "$destination" >&2
  exit 1
fi
git init -q -b main "$destination"
cd "$destination"
git config user.name "Workshop Example"
git config user.email "workshop@example.invalid"
git config commit.gpgsign false
printf '# Onboarding\n\nRead the setup guide.\n' > "Old Notes.md"
git add .
git commit -qm "Start the onboarding guide"
printf 'Temporary reviewer checklist\n' > temporary.txt
git add .
git commit -qm "Add a temporary reviewer checklist"
git rm -q temporary.txt
git mv "Old Notes.md" "Onboarding Notes.md"
printf '\x00\x01\x02\x01' > sample.bin
git add .
git commit -qm "Rename the guide and add a sample asset"
printf 'Demo repository: %s\n' "$PWD"
