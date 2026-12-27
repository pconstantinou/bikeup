#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/docs/api-html"
mkdir -p "$OUT"

python3 - "$ROOT" "$OUT" <<'PY'
import html, pathlib, re, sys
root = pathlib.Path(sys.argv[1])
out = pathlib.Path(sys.argv[2])
proto_dir = root / "proto" / "bikeup" / "v1"

def parse_proto(path: pathlib.Path):
    text = path.read_text()
    services = []
    current = None
    pending_comment = []
    for raw in text.splitlines():
        line = raw.strip()
        if line.startswith("//"):
            pending_comment.append(line[2:].strip())
            continue
        m = re.match(r"service\s+(\w+)", line)
        if m:
            current = {"name": m.group(1), "comment": " ".join(pending_comment), "rpcs": []}
            services.append(current)
            pending_comment = []
            continue
        m = re.match(r"rpc\s+(\w+)\((\w+)\)\s+returns\s+\((\w+)\)", line)
        if m and current is not None:
            current["rpcs"].append({
                "name": m.group(1),
                "request": m.group(2),
                "response": m.group(3),
                "comment": " ".join(pending_comment),
            })
            pending_comment = []
            continue
        if line and not line.startswith("option") and not line.startswith("syntax") and not line.startswith("package") and not line.startswith("import"):
            pending_comment = []
    parsed_messages = []
    field_re = re.compile(
        r"(optional\s+)?(repeated\s+)?([\w.]+)\s+(\w+)\s*=\s*(\d+)\s*(?:\[(.*?)\])?\s*;",
        re.S,
    )
    for match in re.finditer(r"message\s+(\w+)\s*\{", text):
        name = match.group(1)
        start = match.end()
        depth = 1
        i = start
        while i < len(text) and depth:
            if text[i] == "{":
                depth += 1
            elif text[i] == "}":
                depth -= 1
            i += 1
        body = text[start : i - 1]
        fields = []
        for fm in field_re.finditer(body):
            rules = " ".join((fm.group(6) or "").split())
            fields.append({
                "optional": bool(fm.group(1)),
                "repeated": bool(fm.group(2)),
                "type": fm.group(3),
                "name": fm.group(4),
                "rules": rules,
            })
        parsed_messages.append({"name": name, "fields": fields})
    return services, parsed_messages

all_services = []
all_messages = []
for path in sorted(proto_dir.glob("*.proto")):
    services, messages = parse_proto(path)
    all_services.extend(services)
    all_messages.extend(messages)

def render():
    parts = ["""<!doctype html>
<html lang="en"><head><meta charset="utf-8"/>
<title>BikeUp API</title>
<style>
body{font-family:Helvetica,Arial,sans-serif;margin:0;background:#f7f7fa;color:#242428}
header{background:#111114;color:#fff;padding:24px}
h1{margin:0}
main{max-width:960px;margin:0 auto;padding:24px}
section{background:#fff;border-radius:16px;padding:20px;margin:16px 0;box-shadow:0 8px 24px rgba(36,36,40,.08)}
code{background:#f0f0f4;padding:2px 6px;border-radius:6px}
table{width:100%;border-collapse:collapse}
td,th{border-bottom:1px solid #ececf0;text-align:left;padding:8px}
.muted{color:#6d6d78}
</style></head><body>
<header><h1>BikeUp gRPC API</h1><p>Readable reference generated from proto files.</p></header>
<main>
<p>Authenticated RPCs require <code>Authorization: Bearer &lt;jwt&gt;</code>. Public RPCs are CreateAccount, Login, and LoginWithGoogle. GetAccount requires a bearer token.</p>
"""]
    for svc in all_services:
        parts.append(f"<section><h2>{html.escape(svc['name'])}</h2><p class='muted'>{html.escape(svc['comment'])}</p>")
        for rpc in svc["rpcs"]:
            parts.append(
                f"<h3>{html.escape(rpc['name'])}</h3>"
                f"<p>{html.escape(rpc['comment'] or 'See request and response types below.')}</p>"
                f"<p><code>{html.escape(rpc['request'])}</code> → <code>{html.escape(rpc['response'])}</code></p>"
            )
        parts.append("</section>")
    parts.append("<section><h2>Messages</h2>")
    for msg in all_messages:
        parts.append(f"<h3>{html.escape(msg['name'])}</h3><table><tr><th>Field</th><th>Type</th><th>Validation</th></tr>")
        for f in msg["fields"]:
            prefix = ("repeated " if f["repeated"] else "") + ("optional " if f["optional"] else "")
            rules = f.get("rules") or "—"
            parts.append(
                f"<tr><td><code>{html.escape(f['name'])}</code></td>"
                f"<td>{html.escape(prefix + f['type'])}</td>"
                f"<td><code>{html.escape(rules)}</code></td></tr>"
            )
        parts.append("</table>")
    parts.append("</section></main></body></html>")
    return "\n".join(parts)

(out / "index.html").write_text(render())
print(f"wrote {out / 'index.html'}")
PY
