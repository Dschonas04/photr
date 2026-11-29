#!/bin/sh
# Legt das Secret photr-secrets mit zufälligen Werten an, falls es noch fehlt.
# Ein vorhandenes bleibt unangetastet, sonst passte das Datenbankpasswort nicht
# mehr zur bestehenden Datenbank.
set -eu
if kubectl -n photr get secret photr-secrets >/dev/null 2>&1; then
  echo "Secret photr-secrets ist schon da."
  exit 0
fi
db=$(openssl rand -hex 24)
kubectl -n photr create secret generic photr-secrets \
  --from-literal=DB_PASSWORD="$db" \
  --from-literal=POSTGRES_PASSWORD="$db" \
  --from-literal=JWT_SECRET="$(openssl rand -hex 32)"
echo "Secret photr-secrets mit zufälligen Werten angelegt."
