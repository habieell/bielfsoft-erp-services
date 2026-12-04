#!/usr/bin/env bash
set -euo pipefail

# Daily PostgreSQL logical backup on VPS SUMOPOD (retains last 14 days)
BACKUP_DIR="/opt/bielsoft-erp/backups"
TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
FILE="${BACKUP_DIR}/erp_${TIMESTAMP}.sql.gz"

mkdir -p "${BACKUP_DIR}"
docker compose -f /opt/bielsoft-erp/repo/deploy/sumopod/docker-compose.prod.yml exec -T postgres \
  pg_dump -U "${DB_USER}" -d "${DB_NAME}" --clean --if-exists | gzip > "${FILE}"

# Verify non-empty archive
test -s "${FILE}"
find "${BACKUP_DIR}" -name "erp_*.sql.gz" -mtime +14 -delete
echo "Backup verified: ${FILE}"
