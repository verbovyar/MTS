#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORK_DIR="$ROOT_DIR/work"
OGEN_DIR="$WORK_DIR/ogen"
OGEN_TAG="v1.20.3"

if [[ -d "$OGEN_DIR/.git" ]]; then
  echo "Каталог $OGEN_DIR уже существует. Удалите его или переименуйте."
  exit 1
fi

mkdir -p "$WORK_DIR"

echo "1/5 Клонирую ogen $OGEN_TAG..."
git clone --depth 1 --branch "$OGEN_TAG" https://github.com/ogen-go/ogen.git "$OGEN_DIR"

echo "2/5 Применяю патч x-description..."
git -C "$OGEN_DIR" apply --unidiff-zero "$ROOT_DIR/patches/0001-add-x-description.patch"

echo "3/5 Копирую пример CRUD..."
mkdir -p "$OGEN_DIR/examples/task-api"
cp -R "$ROOT_DIR/task-api/." "$OGEN_DIR/examples/task-api/"
cp "$ROOT_DIR/README.md" "$OGEN_DIR/README_TASK.md"
mkdir -p "$OGEN_DIR/task_solution"
cp "$ROOT_DIR/patches/0001-add-x-description.patch" "$OGEN_DIR/task_solution/"

echo "4/5 Генерирую код..."
(
  cd "$OGEN_DIR/examples/task-api"
  go run github.com/ogen-go/ogen/cmd/ogen --clean --package oas --target internal/oas openapi.yaml
  go mod tidy
)

echo "5/5 Запускаю проверки..."
(
  cd "$OGEN_DIR"
  go test ./gen/ir
)
(
  cd "$OGEN_DIR/examples/task-api"
  go test ./...
  ./check_generated.sh
)

echo
echo "Готово. Итоговый репозиторий: $OGEN_DIR"
echo "Сервер: cd $OGEN_DIR/examples/task-api && go run ./cmd/server"
echo "Клиент: cd $OGEN_DIR/examples/task-api && go run ./cmd/client"
