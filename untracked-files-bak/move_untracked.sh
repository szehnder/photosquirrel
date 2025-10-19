#!/bin/bash

git ls-files --others --exclude-standard | while read -r file; do
  target_dir="untracked-files-bak/$(dirname "$file")"
  mkdir -p "$target_dir"
  mv "$file" "$target_dir/"
done
