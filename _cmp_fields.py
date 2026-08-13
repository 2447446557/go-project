import urllib.request
import urllib.parse
import json

def q1(host, db, query):
    url = host.rstrip("/") + "/query?" + urllib.parse.urlencode({"db": db, "q": query})
    with urllib.request.urlopen(url, timeout=60) as r:
        return json.loads(r.read().decode())

host = "http://10.253.253.247:8086"
# website-like field codes
wanted = [
    "deml_", "lcw", "lcw_", "ecw", "ecw_", "st", "st_", "md_", "alm_", "the", "cop",
    "setDeviceOpen", "setRaTe",
    "te", "hum", "ps", "fw", "ia", "ib", "ic", "ua", "ub", "uc", "ep", "eq",
    "sc", "sf", "fa_co", "pm25", "aqi",
]

# scan measurements for matching fields
ms = q1(host, "dirac_test", "SHOW MEASUREMENTS LIMIT 500")
vals = (((ms.get("results") or [{}])[0].get("series") or [{}])[0].get("values") or [])
print("scan measurements", len(vals))

hits = {k: [] for k in wanted}
value_only = 0
rich = 0
for row in vals:
    m = row[0]
    if any(x in m for x in ("_hour", "_minute", "channel_data")):
        continue
    fk = q1(host, "dirac_test", f'SHOW FIELD KEYS FROM "{m}"')
    fields = (((fk.get("results") or [{}])[0].get("series") or [{}])[0].get("values") or [])
    keys = [f[0] for f in fields]
    if keys == ["value"]:
        value_only += 1
        continue
    rich += 1
    for k in wanted:
        if k in keys and len(hits[k]) < 3:
            hits[k].append(m)

print("value_only=", value_only, "rich=", rich)
for k, ms_ in hits.items():
    print(f"{k}: {ms_ if ms_ else 'NOT FOUND in sampled measurements'}")

# specifically look for chiller-like fields deml_/lcw
print("\n=== measurements containing deml_ or lcw ===")
found = 0
for row in vals:
    m = row[0]
    if any(x in m for x in ("_hour", "_minute", "channel_data")):
        continue
    fk = q1(host, "dirac_test", f'SHOW FIELD KEYS FROM "{m}"')
    fields = (((fk.get("results") or [{}])[0].get("series") or [{}])[0].get("values") or [])
    keys = set(f[0] for f in fields)
    if {"deml_", "lcw"} & keys or {"lcw_", "ecw_"} & keys:
        print(m, sorted(keys))
        found += 1
        if found >= 5:
            break
print("found chiller-like", found)
