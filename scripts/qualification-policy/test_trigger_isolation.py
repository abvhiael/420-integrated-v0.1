import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location("trigger_guard",Path(__file__).with_name("verify-trigger-isolation.py"))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
BASE = "name: expensive\non:\n  pull_request:\n    paths:\n      - 'src/**'\n  workflow_dispatch:\npermissions:\n  contents: read\njobs:\n  actual:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo preserved\n"
GOOD = BASE.replace("  pull_request:\n    paths:\n      - 'src/**'\n", "")

class WorkflowIsolationTests(unittest.TestCase):
    def test_authorized_dispatch_keeps_complete_jobs(self):
        self.assertTrue(module.check(BASE,GOOD,"synthetic"))
    def test_implicit_level3_fails(self):
        with self.assertRaisesRegex(ValueError,"implicit"):
            module.check(BASE,BASE,"synthetic")
    def test_loss_of_test_coverage_fails(self):
        with self.assertRaisesRegex(ValueError,"inventory"):
            module.check(BASE,GOOD.replace("echo preserved","echo omitted"),"synthetic")
    def test_loss_of_dispatch_fails(self):
        with self.assertRaisesRegex(ValueError,"dispatch"):
            module.check(BASE,GOOD.replace("  workflow_dispatch:\n",""),"synthetic")
    def test_exp19_exact_hsm_r04_gate_keeps_qualification_job(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_ORIGINAL_QUALIFY + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_ORIGINAL_QUALIFY, module.EXP19_HSM_R04_GATE)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (new.replace("echo retained","echo omitted"),new.replace("isolated != 'true'","isolated != 'false'"),old):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_sb17_gate_keeps_hsm_gate_and_qualification_job(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R04_GATE + "    runs-on: ubuntu-latest\n    steps:\n      run: echo retained\n"
        new = old.replace(module.EXP19_HSM_R04_GATE, module.EXP19_SB17_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (new.replace("echo retained","echo omitted"),new.replace("needs.sb17-scope.outputs.isolated != 'true'","needs.sb17-scope.outputs.isolated != 'false'"),old):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_r09_gate_keeps_previous_gates_and_full_job(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_SB17_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_SB17_GATE, module.EXP19_HSM_R09_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (old,new.replace("echo retained","echo omitted"),new.replace("needs.hsm-r09-scope.outputs.isolated != 'true'","needs.hsm-r09-scope.outputs.isolated != 'false'"),new.replace("needs.sb17-scope.outputs.isolated != 'true'","needs.sb17-scope.outputs.isolated != 'false'"),new.replace("implementation/hsm-r09-merchant-operations","implementation/anything")):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_r10_gate_retains_all_previous_gates(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R09_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_HSM_R09_GATE, module.EXP19_HSM_R10_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (old,new.replace("echo retained","echo omitted"),new.replace("needs.hsm-r10-scope.outputs.isolated != 'true'","needs.hsm-r10-scope.outputs.isolated != 'false'"),new.replace("needs.hsm-r09-scope.outputs.isolated != 'true'","needs.hsm-r09-scope.outputs.isolated != 'false'"),new.replace("implementation/hsm-r10-indexer-analytics","implementation/anything")):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_r11_gate_retains_all_previous_gates(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R10_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_HSM_R10_GATE, module.EXP19_HSM_R11_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (old,new.replace("echo retained","echo omitted"),new.replace("needs.hsm-r11-scope.outputs.isolated != 'true'","needs.hsm-r11-scope.outputs.isolated != 'false'"),new.replace("needs.hsm-r10-scope.outputs.isolated != 'true'","needs.hsm-r10-scope.outputs.isolated != 'false'"),new.replace("implementation/hsm-r11-shared-services","implementation/anything")):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_r12_gate_retains_all_previous_gates(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R11_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_HSM_R11_GATE, module.EXP19_HSM_R12_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (old,new.replace("echo retained","echo omitted"),new.replace("needs.hsm-r12-scope.outputs.isolated != 'true'","needs.hsm-r12-scope.outputs.isolated != 'false'"),new.replace("needs.hsm-r11-scope.outputs.isolated != 'true'","needs.hsm-r11-scope.outputs.isolated != 'false'"),new.replace("implementation/hsm-r12-persistence-recovery","implementation/anything")):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_r13_gate_retains_all_previous_gates(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R12_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_HSM_R12_GATE, module.EXP19_HSM_R13_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (old,new.replace("echo retained","echo omitted"),new.replace("needs.hsm-r13-scope.outputs.isolated != 'true'","needs.hsm-r13-scope.outputs.isolated != 'false'"),new.replace("needs.hsm-r12-scope.outputs.isolated != 'true'","needs.hsm-r12-scope.outputs.isolated != 'false'"),new.replace("implementation/hsm-r13-security-supply-chain","implementation/anything")):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_r14_gate_retains_all_previous_gates(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R13_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_HSM_R13_GATE, module.EXP19_HSM_R14_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (old,new.replace("echo retained","echo omitted"),new.replace("needs.hsm-r14-scope.outputs.isolated != 'true'","needs.hsm-r14-scope.outputs.isolated != 'false'"),new.replace("needs.hsm-r13-scope.outputs.isolated != 'true'","needs.hsm-r13-scope.outputs.isolated != 'false'"),new.replace("implementation/hsm-r14-deployment-packaging","implementation/anything")):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_r15_gate_retains_all_previous_gates(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R14_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_HSM_R14_GATE, module.EXP19_HSM_R15_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (old,new.replace("echo retained","echo omitted"),new.replace("needs.hsm-r15-scope.outputs.isolated != 'true'","needs.hsm-r15-scope.outputs.isolated != 'false'"),new.replace("needs.hsm-r14-scope.outputs.isolated != 'true'","needs.hsm-r14-scope.outputs.isolated != 'false'"),new.replace("implementation/hsm-r15-unified-qualification","implementation/anything")):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_exact_r16_gate_retains_all_previous_gates(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R15_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        new = old.replace(module.EXP19_HSM_R15_GATE, module.EXP19_HSM_R16_GATE)
        self.assertNotEqual(old,new)
        self.assertTrue(module.check(old,new,"explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new,new,"explorer-exp-1-9.yml"))
        for altered in (old,new.replace("echo retained","echo omitted"),new.replace("needs.hsm-r16-scope.outputs.isolated != 'true'","needs.hsm-r16-scope.outputs.isolated != 'false'"),new.replace("needs.hsm-r15-scope.outputs.isolated != 'true'","needs.hsm-r15-scope.outputs.isolated != 'false'"),new.replace("implementation/hsm-r16-final-freeze","implementation/anything")):
            with self.assertRaises(ValueError):
                module.check(new,altered,"explorer-exp-1-9.yml")
    def test_exp19_hz_r02_exact_wrapper_preserves_all_jobs(self):
        old = "name: Explorer\non:\n  workflow_dispatch:\n" + module.EXP19_PUSH + "\njobs:\n" + module.EXP19_HSM_R16_GATE + "    runs-on: ubuntu-latest\n    steps:\n      - run: echo retained\n"
        top, jobs = old.split("\njobs:\n", 1)
        result = []
        for line in jobs.splitlines(keepends=True):
            if line.startswith("  ") and not line.startswith("    ") and line.rstrip().endswith(":"):
                result.append(line)
                if line == "  hsm-r16-scope:\n":
                    result.append("    needs: [hz-r02-scope]\n")
                continue
            if line.startswith("    needs: ["):
                line = line.replace("    needs: [", "    needs: [hz-r02-scope, ", 1)
            elif line.startswith("    if: "):
                line = module.EXP19_HZ_R02_PREFIX + line[8:].rstrip("\n") + ")\n"
            result.append(line)
        new = top + "\njobs:\n" + module.EXP19_HZ_R02_SCOPE + "".join(result)
        self.assertTrue(module.check(old, new, "explorer-exp-1-9.yml"))
        self.assertTrue(module.check(new, new, "explorer-exp-1-9.yml"))
        for altered in (old, new.replace("echo retained", "echo omitted"),
                        new.replace("needs.hz-r02-scope.outputs.isolated != 'true'", "needs.hz-r02-scope.outputs.isolated != 'false'", 1),
                        new.replace("implementation/hz-r02-creative-registry", "implementation/anything", 1)):
            with self.assertRaises(ValueError):
                module.check(new, altered, "explorer-exp-1-9.yml")

    def test_exp19_hz_r03_scope_matches_only_exact_extension(self):
        old = "\njobs:\n" + module.EXP19_HZ_R02_SCOPE
        new = "\njobs:\n" + module.EXP19_HZ_R03_SCOPE
        tail = "  retained:\n    needs: [hz-r02-scope]\n" + module.EXP19_HZ_R02_PREFIX + "true)\n    runs-on: ubuntu-latest\n"
        self.assertEqual(module.normalize_exp19_hz_r02(new + tail), module.normalize_exp19_hz_r02(old + tail))
        with self.assertRaises(ValueError):
            module.normalize_exp19_hz_r02((new + tail).replace("implementation/hz-r03-rights", "implementation/arbitrary", 1))

    def test_exp19_hz_r04_scope_matches_only_exact_extension(self):
        old = "\njobs:\n" + module.EXP19_HZ_R03_SCOPE
        new = "\njobs:\n" + module.EXP19_HZ_R04_SCOPE
        tail = "  retained:\n    needs: [hz-r02-scope]\n" + module.EXP19_HZ_R02_PREFIX + "true)\n    runs-on: ubuntu-latest\n"
        self.assertEqual(module.normalize_exp19_hz_r02(new + tail), module.normalize_exp19_hz_r02(old + tail))
        with self.assertRaises(ValueError):
            module.normalize_exp19_hz_r02((new + tail).replace("implementation/hz-r04-media", "implementation/arbitrary", 1))

    def test_exp19_hz_r05_scope_matches_only_exact_extension(self):
        old = "\njobs:\n" + module.EXP19_HZ_R04_SCOPE
        new = "\njobs:\n" + module.EXP19_HZ_R05_SCOPE
        tail = "  retained:\n    needs: [hz-r02-scope]\n" + module.EXP19_HZ_R02_PREFIX + "true)\n    runs-on: ubuntu-latest\n"
        self.assertEqual(module.normalize_exp19_hz_r02(new + tail), module.normalize_exp19_hz_r02(old + tail))
        with self.assertRaises(ValueError):
            module.normalize_exp19_hz_r02((new + tail).replace("implementation/hz-r05-economics", "implementation/arbitrary", 1))

    def test_exp19_hz_r06_scope_matches_only_exact_extension(self):
        old = "\njobs:\n" + module.EXP19_HZ_R05_SCOPE
        new = "\njobs:\n" + module.EXP19_HZ_R06_SCOPE
        tail = "  retained:\n    needs: [hz-r02-scope]\n" + module.EXP19_HZ_R02_PREFIX + "true)\n    runs-on: ubuntu-latest\n"
        self.assertEqual(module.normalize_exp19_hz_r02(new + tail), module.normalize_exp19_hz_r02(old + tail))
        with self.assertRaises(ValueError):
            module.normalize_exp19_hz_r02((new + tail).replace("implementation/hz-r06-service", "implementation/arbitrary", 1))

    def test_header_change_fails(self):
        with self.assertRaisesRegex(ValueError,"header"):
            module.check(BASE,GOOD.replace("name: expensive","name: unrelated"),"synthetic")

if __name__ == "__main__":
    unittest.main()
