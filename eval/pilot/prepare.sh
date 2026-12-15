set -euo pipefail
go build -o /tmp/pack ./eval/pilot
git clone --bare --quiet --single-branch --no-tags https://github.com/sympy/sympy.git /tmp/sympy.git
docker build -q -t pilot-python - <<'DOCKER'
FROM python:3.11-slim
RUN pip install --no-cache-dir mpmath==1.3.0 pytest==7.4.4 hypothesis==6.98.0
DOCKER
python3 eval/pilot/check.py prepare
