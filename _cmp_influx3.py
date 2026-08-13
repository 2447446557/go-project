import urllib.request
import json

token = "apiv3_rWv4RthSoq8JF5ZiKOiDEm4omyRXOjf_OGnnbMgFmFZLEsMWCu66wm31qimPjfw4v87GH0X_ILCbKAv0wauNMQ"
host = "http://10.253.110.205:8181"
headers = {
    "Authorization": "Bearer " + token,
    "Content-Type": "application/json",
    "Accept": "application/json",
}

def sql(q):
    body = json.dumps({"db": "dirac_2d", "q": q}).encode()
    req = urllib.request.Request(host + "/api/v3/query_sql", data=body, headers=headers, method="POST")
    with urllib.request.urlopen(req, timeout=60) as r:
        return json.loads(r.read().decode())

print("=== user tables ===")
tables = sql("SELECT table_schema, table_name, table_type FROM information_schema.tables WHERE table_schema NOT IN ('system','information_schema') LIMIT 50")
print(json.dumps(tables, ensure_ascii=False)[:3000])

print("=== columns sample ===")
cols = sql("SELECT table_name, column_name, data_type FROM information_schema.columns WHERE table_schema NOT IN ('system','information_schema') LIMIT 100")
print(json.dumps(cols, ensure_ascii=False)[:4000])

# Try to find columns matching device fields
print("=== columns matching deml_/lcw/st ===")
match = sql("""
SELECT table_name, column_name
FROM information_schema.columns
WHERE table_schema NOT IN ('system','information_schema')
  AND (column_name IN ('deml_','lcw','st','sc','md_','ecw','setDeviceOpen')
       OR column_name LIKE 'tr_%')
LIMIT 100
""")
print(json.dumps(match, ensure_ascii=False)[:3000])
