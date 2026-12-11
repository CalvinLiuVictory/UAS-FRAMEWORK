#!/usr/bin/env python3
"""Hasilkan docs/openapi.yaml dari docs/api-table.md dan docs/erd.md dari prisma/schema.prisma.
Jalankan: python3 scripts/gen-docs.py  (ulangi setiap tabel API atau skema berubah)."""
import re, json, pathlib
root = pathlib.Path(__file__).resolve().parent.parent
# ---------- OpenAPI ----------
rows = []
for line in (root/"docs/api-table.md").read_text(encoding="utf-8").splitlines():
    c = [x.strip() for x in line.strip().strip("|").split("|")]
    if len(c) >= 8 and c[0].isdigit():
        rows.append(c)
paths = {}
for n, method, path, purpose, role, body, resp, trace in [r[:8] for r in rows]:
    p = path.strip("`").split(" ")[0].split("?")[0]
    p = re.sub(r"\[\.\.\.nextauth\]", "auth/{nextauth}", p)
    p = re.sub(r"\[(\w+)\]", r"{\1}", p)
    m = method.lower()
    params = [{"name": x, "in": "path", "required": True, "schema": {"type": "string"}} for x in re.findall(r"\{(\w+)\}", p)]
    q = re.search(r"\?(.+?)(`|$)", path)
    codes = sorted(set(re.findall(r"\b([1-5]\d\d)\b", resp))) or ["200"]
    responses = {c: {"description": resp.replace("`", "")[:200]} for c in codes}
    responses.setdefault("400", {"description": "VALIDATION_FAILED"}) if body not in ("—", "") else None
    if role.strip() != "V":
        responses.setdefault("401", {"description": "UNAUTHENTICATED"})
        responses.setdefault("403", {"description": "FORBIDDEN"})
    op = {"summary": purpose, "description": f"Peran: {role}. Terlacak ke: {trace.replace('`','')}",
          "x-roles": role.split(), "responses": responses}
    if params: op["parameters"] = params
    if body not in ("—", ""):
        op["requestBody"] = {"description": body.replace("`", ""), "content": {("multipart/form-data" if body.startswith("multipart") else "application/json"): {"schema": {"type": "object"}}}}
    if role.strip() != "V": op["security"] = [{"sessionCookie": []}]
    paths.setdefault(p, {})[m] = op
spec = {"openapi": "3.0.3",
        "info": {"title": "Beli-O API", "version": "1.0.0", "description": "Dihasilkan dari docs/api-table.md oleh scripts/gen-docs.py. Format error: {error:{code,message,details}}."},
        "servers": [{"url": "https://beli-o.vercel.app"}],
        "components": {"securitySchemes": {"sessionCookie": {"type": "apiKey", "in": "cookie", "name": "authjs.session-token"}}},
        "paths": dict(sorted(paths.items()))}
(root/"docs/openapi.json").write_text(json.dumps(spec, indent=2, ensure_ascii=False), encoding="utf-8")
# ---------- ERD ----------
src = (root/"prisma/schema.prisma").read_text(encoding="utf-8").replace("\r", "")
models = dict(re.findall(r"^model (\w+) \{\n(.*?)^\}", src, re.S | re.M))
enums = set(re.findall(r"^enum (\w+)", src, re.M))
out = ["# ERD final (C4)", "", "Dihasilkan dari `prisma/schema.prisma` oleh `scripts/gen-docs.py`; selalu cocok dengan skema yang diimplementasikan.", "", "```mermaid", "erDiagram"]
rel = []
for name, bodytxt in models.items():
    out.append(f"  {name} {{")
    for ln in bodytxt.splitlines():
        ln = ln.strip()
        m = re.match(r"(\w+)\s+(\w+)(\[\])?(\?)?(.*)", ln)
        if not m or ln.startswith("//") or ln.startswith("@@"): continue
        f, t, arr, opt, rest = m.groups()
        if t in models:
            mm = re.search(r"@relation\([^)]*fields:\s*\[(\w+)", rest)
            if mm and not arr: rel.append((t, name, f, bool(opt)))
            continue
        tag = " PK" if "@id" in rest else (" UK" if "@unique" in rest else "")
        out.append(f"    {'enum' if t in enums else t} {f}{tag}")
    out.append("  }")
for parent, child, f, opt in rel:
    out.append(f"  {parent} {'|o' if opt else '||'}--o{{ {child} : \"{f}\"")
out += ["```", "", "## Kamus data singkat", "", "| Tabel | Kolom |", "|---|---|"]
for name, bodytxt in models.items():
    cols = [re.match(r"(\w+)", l.strip()).group(1) for l in bodytxt.splitlines()
            if l.strip() and not l.strip().startswith(("//", "@@")) and re.match(r"\w+\s+\w+", l.strip()) and re.match(r"\w+\s+(\w+)", l.strip()).group(1) not in models]
    out.append(f"| {name} | {', '.join(cols)} |")
(root/"docs/erd.md").write_text("\n".join(out) + "\n", encoding="utf-8")
print(len(rows), "baris API;", len(paths), "path;", len(models), "tabel;", len(rel), "relasi")
