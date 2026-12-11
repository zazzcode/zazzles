"""Offline CLI-boundary regressions for the installed bounded comparison verifier."""
import hashlib
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HELPER = Path(__file__).resolve().parents[2] / "assets/skills/zazzles-dependency-remediation/scripts/compare-batches.py"
SIDE = "s-" + "1" * 64
AFTER = "s-" + "2" * 64
FAKE = '''#!/usr/bin/env python3
import hashlib,json,sys
from pathlib import Path
def arg(name): return sys.argv[sys.argv.index(name)+1]
mode=Path(__file__).with_name("mode").read_text()
s="s-"+"1"*64
a=s if arg("--before")==arg("--after") else "s-"+"2"*64
if s!=a and "--gate" not in sys.argv:
 print(json.dumps({"error":"gate_flag_missing"}),file=sys.stderr);sys.exit(2)
ts={"new":int(mode=="global-new"),"inconclusive":int(mode=="global-inconclusive"),"cleared":12,"remaining":1}
coverage=[{"project":"*","dimension":d,"status":"complete","reasons":[]} for d in ["detection","graph","member_reach"]]
summary=dict(schema="zazzles.audit.comparison/v1",kind="summary",algorithm="audit-compare-1",status="partial",status_reasons=["discovery_incomplete"],binding={"status":"bound"},coverage=coverage,before_id=s,after_id=a,objective_id=None,objective_result=None,comparison_id="x-"+"3"*64,counts={"advisory_transitions":{"whole":ts},"copy":{"whole":None},"record":{"whole":None}},detail_sha256="0"*64)
if "--objective" in sys.argv:
 obj=json.loads(Path(arg("--objective")).read_text())
 targets=obj["targets"]
 if len(targets)>2 or mode=="singleton":
  msg="the reconciled summary is 20000 bytes, over its 16384-byte cap"
  if mode=="other-limit": msg="detail stream over cap"
  print(json.dumps({"error":"comparison_limit","message":msg}),file=sys.stderr);sys.exit(3)
 def key(t):return t["unit"]+"|"+t["ecosystem"]+":"+t["dir"]+"|"+t["id"]+"|"+t["advisory"]
 out=[{"key":key(t),"outcome":"cleared","row_id":"r-"+hashlib.sha256(key(t).encode()).hexdigest()} for t in targets]
 if mode=="omit":out.pop()
 if mode=="repeat":out.append(out[0])
 if mode=="swap-key":out[0]["key"]+="bogus"
 if mode=="remaining":out[0]["outcome"]="remaining"
 if mode=="pair":summary["after_id"]=s
 h=hashlib.sha256(json.dumps(obj).encode()).hexdigest()
 summary.update(objective_id="o-"+h,comparison_id="x-"+h,objective_result={"kind":"bounded","result":"open" if mode=="open" else "met_in_compared_state","reasons":["before_predicate_clears"],"regressions":int(mode=="regress"),"targets":out})
print(json.dumps(summary))
if s!=a and mode=="live":
 print(json.dumps({"error":"promotion_held","reasons":["no_common_frozen_source"]}),file=sys.stderr);sys.exit(4)
'''


class Batching(unittest.TestCase):
    def invoke(self, mode="", size=7):
        with tempfile.TemporaryDirectory() as tmp:
            p = Path(tmp)
            audit = p / "audit"
            audit.write_text(FAKE.replace("#!/usr/bin/env python3", "#!" + sys.executable))
            audit.chmod(0o700)
            (p / "mode").write_text(mode)
            targets = [dict(unit="copy", ecosystem="npm", dir=".", id="c-" + str(i), advisory="adv") for i in range(size)]
            if mode == "duplicate-input":
                targets.append(targets[0])
            objective = dict(schema="zazzles.audit.comparison-objective/v1", kind="bounded", scope="all",
                             projects=[dict(ecosystem="npm", dir=".", members=["."])], before_id=SIDE, targets=targets)
            data = json.dumps(objective).encode()
            obj = p / "objective.json"
            obj.write_bytes(data)
            out = p / "run"
            proc = subprocess.run([sys.executable, str(HELPER), "--audit", str(audit), "--before", str(p/"before"),
                                   "--after", str(p/"after"), "--objective", str(obj), "--objective-sha256",
                                   "0"*64 if mode=="pin" else hashlib.sha256(data).hexdigest(), "--before-id",
                                   AFTER if mode=="parent" else SIDE, "--out", str(out)], capture_output=True)
            self.assertTrue(HELPER.is_file(), "missing installed batch verifier")
            receipt = out / "receipt.json"
            if mode:
                self.assertNotEqual(proc.returncode, 0, mode)
                self.assertFalse(receipt.exists(), mode)
                if mode=="live":
                    self.assertIn(b"no_common_frozen_source", proc.stderr)
                    self.assertTrue((out / "whole-summary.json").is_file())
            else:
                self.assertEqual(proc.returncode, 0, proc.stderr)
                result = json.loads(receipt.read_text())
                self.assertEqual(result["target_count"], size)
                self.assertEqual(len(result["parts"]), 1 if size==1 else 4)
                self.assertEqual(result["before_id"], SIDE)
                self.assertEqual(result["after_id"], AFTER)

    def test_success(self):
        self.invoke()
        self.invoke(size=1)

    def test_holds(self):
        for mode in ("global-new","global-inconclusive","omit","repeat","swap-key","remaining","pair","open",
                     "regress","duplicate-input","pin","parent","singleton","other-limit","live"):
            with self.subTest(mode=mode):
                self.invoke(mode)

if __name__ == "__main__":
    unittest.main()
