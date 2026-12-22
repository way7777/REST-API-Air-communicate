#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
umask 077
if [ -e .env.lab6 ]; then
  echo "Файл .env.lab6 уже существует. Сохранены прежние пароли."
  exit 0
fi
admin=$(openssl rand -hex 18)
pilot=$(openssl rand -hex 18)
db=$(openssl rand -hex 18)
set -C
printf 'ADMIN_PASSWORD=%s\nPILOT_PASSWORD=%s\nPILOT_ID=1\nDB_PASSWORD=%s\n' "$admin" "$pilot" "$db" > .env.lab6
echo "Создан .env.lab6. Не публикуйте его и не показывайте на снимках."
