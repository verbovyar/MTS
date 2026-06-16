#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

if [[ ! -d internal/oas ]]; then
  echo "Сначала выполните: go generate ./..."
  exit 1
fi

texts=(
  "Saves the task in memory."
  "Reads tasks from in-memory storage."
  "Replaces the task stored by its id."
  "Reads one task from in-memory storage."
  "Removes the task from in-memory storage."
)

for text in "${texts[@]}"; do
  if ! grep -R -F "$text" internal/oas >/dev/null; then
    echo "Не найден сгенерированный комментарий: $text"
    exit 1
  fi
done

echo "Все x-description попали в сгенерированный код."
