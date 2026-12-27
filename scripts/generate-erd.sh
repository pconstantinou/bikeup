#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DATABASE_URL="${DATABASE_URL:-postgres://bikeup:bikeup@127.0.0.1:5433/bikeup?sslmode=disable}"
OUT="$ROOT/docs/schema"
mkdir -p "$OUT"

python3 - "$DATABASE_URL" "$OUT" <<'PY'
import os, subprocess, sys, pathlib
url = sys.argv[1]
out = pathlib.Path(sys.argv[2])

sql = """
SELECT table_name, column_name, data_type, is_nullable
FROM information_schema.columns
WHERE table_schema = 'public'
ORDER BY table_name, ordinal_position;
"""
env = os.environ.copy()
# Prefer dockerized psql if local psql is missing.
cmd = ["psql", url, "-At", "-F", "|", "-c", sql]
try:
    raw = subprocess.check_output(cmd, text=True)
except Exception:
    raw = subprocess.check_output(
        ["docker", "compose", "exec", "-T", "postgres", "psql", "-U", "bikeup", "-d", "bikeup", "-At", "-F", "|", "-c", sql],
        text=True,
        cwd=str(out.parent.parent),
    )

tables = {}
for line in raw.splitlines():
    if not line.strip():
        continue
    table, column, dtype, nullable = line.split("|")
    tables.setdefault(table, []).append((column, dtype, nullable))

fk_sql = """
SELECT
  tc.table_name, kcu.column_name, ccu.table_name, ccu.column_name
FROM information_schema.table_constraints tc
JOIN information_schema.key_column_usage kcu
  ON tc.constraint_name = kcu.constraint_name
JOIN information_schema.constraint_column_usage ccu
  ON ccu.constraint_name = tc.constraint_name
WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_schema = 'public';
"""
try:
    fk_raw = subprocess.check_output(["psql", url, "-At", "-F", "|", "-c", fk_sql], text=True)
except Exception:
    fk_raw = subprocess.check_output(
        ["docker", "compose", "exec", "-T", "postgres", "psql", "-U", "bikeup", "-d", "bikeup", "-At", "-F", "|", "-c", fk_sql],
        text=True,
        cwd=str(out.parent.parent),
    )

rels = []
for line in fk_raw.splitlines():
    if line.strip():
        rels.append(line.split("|"))

md = ["# Generated schema ERD", "", "Generated from the live PostgreSQL schema.", "", "```mermaid", "erDiagram"]
for src, scol, dst, dcol in rels:
    md.append(f"  {dst} ||--o{{ {src} : {scol}")
for table, cols in tables.items():
    md.append(f"  {table} {{")
    for column, dtype, nullable in cols:
        md.append(f"    {dtype} {column}")
    md.append("  }")
md.append("```")
md.append("")
(out / "README.md").write_text("\n".join(md))

html = ["<!doctype html><html><head><meta charset='utf-8'><title>BikeUp schema</title>",
        "<script type='module'>import mermaid from 'https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs'; mermaid.initialize({startOnLoad:true});</script>",
        "</head><body><h1>BikeUp schema</h1><pre class='mermaid'>"]
html.append("\n".join(md[md.index("erDiagram"):-1]))
html.append("</pre></body></html>")
(out / "index.html").write_text("\n".join(html))
print(f"wrote {out}")
PY
