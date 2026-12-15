#!/usr/bin/env bash
set -euo pipefail
case "$PROJECT" in
  django|sympy) ;;
  *) exit 2 ;;
esac
go build -o /tmp/pack ./eval/m28
git clone --bare --quiet --single-branch --no-tags "https://github.com/$PROJECT/$PROJECT.git" /tmp/public.git
docker build -q -t pilot-python - <<'DOCKER'
FROM python:3.11-slim
RUN pip install --no-cache-dir mpmath==1.3.0 pytest==7.4.4 hypothesis==6.98.0 asgiref==3.8.1 sqlparse==0.5.3 pytz==2025.2 tzdata==2025.2
DOCKER
if [[ "$PROJECT" == sympy ]]; then
  docker build -q -t legacy-sympy - <<'DOCKER'
FROM python:3.8-slim
RUN pip install --no-cache-dir mpmath==1.2.1 pytest==6.2.5 hypothesis==6.75.3
DOCKER
fi
python3 eval/m28/check.py prepare
