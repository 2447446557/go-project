import urllib.request
import urllib.parse
import json

def q1(host, db, query):
    url = host.rstrip("/") + "/query?" + urllib.parse.urlencode({"db": db, "q": query, "pretty": "true"})
    try:
        with urllib.request.urlopen(url, timeout=30) as r:
            return json.loads(r.read().decode())
    except Exception as e:
        return {"error": str(e)}

# mqSttAgent5 flux host
host248 = "http://10.253.253.248:8086"
print("=== 248 databases ===")
print(json.dumps(q1(host248, "", "SHOW DATABASES"), ensure_ascii=False)[:2500])

for db in ["dirac_test", "dirac", "dirac_2d", "test_1", "dirac_gk", "dirac_multi"]:
    res = q1(host248, db, "SHOW MEASUREMENTS LIMIT 10")
    print(f"=== 248 {db} measurements ===")
    print(json.dumps(res, ensure_ascii=False)[:800])

# Find a measurement with many fields on 247 dirac_*
host247 = "http://10.253.253.247:8086"
for db in ["dirac_test", "dirac_gk", "dirac_multi", "dirac_pre"]:
    # find measurement with >3 fields
    ms = q1(host247, db, "SHOW MEASUREMENTS LIMIT 200")
    vals = (((ms.get("results") or [{}])[0].get("series") or [{}])[0].get("values") or [])
    print(f"{db} measurement_count={len(vals)}")
    found = 0
    for row in vals[:80]:
        m = row[0]
        if "_hour" in m or "_minute" in m or m.startswith("channel_"):
            continue
        fk = q1(host247, db, f'SHOW FIELD KEYS FROM "{m}"')
        fields = (((fk.get("results") or [{}])[0].get("series") or [{}])[0].get("values") or [])
        keys = [f[0] for f in fields]
        if len(keys) >= 4:
            print(f"  RICH {db}.{m} => {keys[:40]}")
            found += 1
            if found >= 3:
                break
    if found == 0:
        # print first non-agg
        for row in vals[:20]:
            m = row[0]
            if "_hour" in m or "_minute" in m:
                continue
            fk = q1(host247, db, f'SHOW FIELD KEYS FROM "{m}"')
            fields = (((fk.get("results") or [{}])[0].get("series") or [{}])[0].get("values") or [])
            print(f"  sample {db}.{m} => {[f[0] for f in fields]}")
            break
