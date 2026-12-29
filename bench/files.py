"""Makes the files that the benchmark reads: files.py FOLDER

main.hcl has 1,000 blocks as a file of Terraform has them, with variables, functions,
templates and comments. cafes.hcl has 1,000 blocks with plain values, for a type of the
program. cafes.json is the same in HCL's JSON form.
"""

import json
import os
import sys

CITIES = ["Montreal", "Laval", "Quebec", "Longueuil", "Gatineau", "Sherbrooke"]
STREETS = ["rue Rachel", "rue Saint-Denis", "avenue du Mont-Royal", "boulevard Saint-Laurent"]

folder = sys.argv[1]

out = ['# The cafes of a region.\nregion = "ca-east"\n']
for i in range(1000):
    out.append(f'''
# Number {i}.
resource "cafe" "c{i}" {{
  name    = "cafe-${{var.region}}-{i}"
  city    = "{CITIES[i % 6]}" # where it stands
  seats   = var.seats[{i % 3}] * {i % 7 + 1} + 2
  taxes   = {i % 40 + 5}.25 * 1.14975
  open    = var.region == "ca-east" && {i} > 10 ? true : false
  label   = upper(join("-", ["a", var.region, "{i}"]))
  drinks  = [for d in var.drinks : "${{d.name}}: ${{d.price}}" if d.price > 3]

  tags = {{
    Region = var.region
    Owner  = "team-{i % 9}"
    Notes  = lower("Open ALL day")
  }}

  address {{
    number = {i + 1}
    street = "{STREETS[i % 4]}"
  }}

  script = <<-EOT
    #!/bin/sh
    echo "${{var.region}} {i}"
    %{{ if var.open }}start{i}%{{ else }}stop{i}%{{ endif }}
  EOT
}}
''')
open(os.path.join(folder, "main.hcl"), "w").write("".join(out))

out = ['region = "ca-east"\n']
cafes = {}
for i in range(1000):
    tags = ["terrace", "wifi", "late"][: i % 3 + 1]
    out.append(f'''
cafe "c{i}" {{
  city  = "{CITIES[i % 6]}"
  seats = {i % 50 + 4}
  taxes = {i % 40 + 5}.25
  open  = {"true" if i % 2 else "false"}
  tags  = {json.dumps(tags)}

  address {{
    number = {i + 1}
    street = "{STREETS[i % 4]}"
  }}
}}
''')
    cafes[f"c{i}"] = {
        "city": CITIES[i % 6], "seats": i % 50 + 4, "taxes": i % 40 + 5.25, "open": bool(i % 2),
        "tags": tags, "address": {"number": i + 1, "street": STREETS[i % 4]},
    }
open(os.path.join(folder, "cafes.hcl"), "w").write("".join(out))
json.dump({"region": "ca-east", "cafe": cafes}, open(os.path.join(folder, "cafes.json"), "w"))
