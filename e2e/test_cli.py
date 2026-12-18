"""Smoke tests for the Gloss executable."""

import json
import os
import re
import shutil
import subprocess
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def write_entry(root, name, text, encoding="utf-8"):
    entry = root / name
    entry.parent.mkdir(parents=True, exist_ok=True)
    entry.write_text(text, encoding=encoding)


def entry_snapshot(root):
    return {path.relative_to(root): path.read_bytes() for path in root.rglob("*.yaml")}


class CLITest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        directory = cls.enterClassContext(tempfile.TemporaryDirectory())
        cls.binary = Path(directory) / "gh-chish-chosh-gloss"
        subprocess.run(
            ["go", "build", "-o", cls.binary, "./cmd/gloss"],
            cwd=ROOT,
            check=True,
            timeout=120,
        )

    def invoke(self, *args, cwd=None, entry=None, env=None):
        child_env = os.environ.copy()
        if env:
            child_env.update({str(key): str(value) for key, value in env.items()})
        return subprocess.run(
            [self.binary, *args],
            capture_output=True,
            check=False,
            cwd=cwd,
            input=entry,
            env=child_env,
            text=True,
            timeout=15,
        )

    def invoke_with_status(self, *args, cwd=None, status=0, env=None):
        result = self.invoke(*args, cwd=cwd, env=env)
        self.assertEqual(result.returncode, status, result.stderr)
        if status:
            self.assertEqual(result.stdout, "")
        else:
            self.assertEqual(result.stderr, "")
        return result

    def test_glossary_crud(self):
        with tempfile.TemporaryDirectory() as directory:

            def glossary(*args, entry=None):
                result = self.invoke(
                    "glossary",
                    args[0],
                    "--glossary-dir",
                    directory,
                    *args[1:],
                    entry=entry,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                return result.stdout

            glossary("create", "atom", "user", entry="kind: noun\nmeaning: A user\n")
            glossary(
                "create",
                "compound",
                "member",
                entry="parts: [user]\nmeaning: A member\n",
            )
            glossary(
                "create",
                "expression",
                "member_name",
                entry=(
                    "parts: [member]\npattern: [compound]\nmeaning: A member\n"
                    "allowed_surfaces: ['ts:function']\n"
                ),
            )
            glossary(
                "create",
                "concept",
                "person",
                entry="meaning: A person\npreferred_expressions: [member_name]\n",
            )
            self.assertEqual(glossary("list", "atom"), "user\n")
            self.assertIn("meaning: A user", glossary("get", "atom", "user"))
            glossary(
                "update",
                "atom",
                "user",
                entry="kind: noun\nmeaning: An account holder\n",
            )
            self.assertIn("meaning: An account holder", glossary("get", "atom", "user"))
            glossary("update", "concept", "person", entry="meaning: A person\n")
            glossary("delete", "expression", "member_name")
            glossary("delete", "compound", "member")
            glossary("delete", "atom", "user")
            self.assertEqual(glossary("list", "atom"), "")
            self.assertEqual(glossary("list", "concept"), "person\n")

    def test_rejected_glossary_edits_preserve_original_bytes(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory)
            write_entry(
                path,
                "atoms/user.yaml",
                "# Keep this entry\nkind: noun\nmeaning: Person\n",
            )
            write_entry(
                path, "compounds/member.yaml", "parts: [user]\nmeaning: Member\n"
            )
            original = entry_snapshot(path)
            attempts = (
                ("delete", None, 'unknown part "user"'),
                ("create", "kind: noun\nmeaning: Other\n", "already exists"),
                ("update", "meaning: Missing kind\n", 'missing required field "kind"'),
                ("update", "meaning: One\nmeaning: Two\n", 'duplicate key "meaning"'),
            )
            for action, entry, message in attempts:
                with self.subTest(action=action, message=message):
                    result = self.invoke(
                        "glossary",
                        action,
                        "--glossary-dir",
                        path,
                        "atom",
                        "user",
                        entry=entry,
                    )
                    self.assertEqual(result.returncode, 1, result.stderr)
                    self.assertEqual(result.stdout, "")
                    self.assertIn(message, result.stderr)
                    self.assertEqual(entry_snapshot(path), original)
            result = self.invoke("validate", "--glossary-dir", path)
            self.assertEqual(result.returncode, 0, result.stderr)

    def test_glossary_json_round_trip_keeps_yaml_storage(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory)

            def glossary(action, *args, entry=None):
                result = self.invoke(
                    "glossary", action, "--glossary-dir", path, *args, entry=entry
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                return result.stdout

            atom = {"kind": "noun", "meaning": "123", "deprecated": False}
            self.assertEqual(
                glossary(
                    "create",
                    "--input-format",
                    "json",
                    "atom",
                    "user",
                    entry=json.dumps(atom),
                ),
                "",
            )
            self.assertTrue((path / "atoms/user.yaml").read_text().startswith("kind:"))
            self.assertEqual(
                json.loads(glossary("get", "--json", "atom", "user")), atom
            )
            self.assertEqual(glossary("list", "--json", "concept"), "[]\n")
            glossary(
                "create",
                "--input-format",
                "yaml",
                "atom",
                "account",
                entry="kind: noun\nmeaning: A customer record\n",
            )
            self.assertEqual(
                json.loads(glossary("list", "--json", "atom")), ["account", "user"]
            )
            atom["meaning"] = "A person\nwith access"
            atom["topics"] = ["product", "accounts"]
            self.assertEqual(
                glossary(
                    "update",
                    "--input-format",
                    "json",
                    "atom",
                    "user",
                    entry=json.dumps(atom),
                ),
                "",
            )
            self.assertEqual(
                json.loads(glossary("get", "--json", "atom", "user")), atom
            )
            self.assertEqual(glossary("list", "atom"), "account\nuser\n")

    def test_rejected_json_glossary_updates_preserve_original_bytes(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory)
            write_entry(path, "atoms/user.yaml", "kind: noun\nmeaning: Person\n")
            original = entry_snapshot(path)
            invalid_entries = (
                (2, '{"kind":', "invalid JSON"),
                (2, "kind: noun\nmeaning: Person", "invalid JSON"),
                (2, "[]", "expected a JSON object"),
                (2, "{} {}", "invalid JSON"),
                (2, r'{"meaning":"One","meani\u006eg":"Two"}', "duplicate key"),
                (2, '{"topics":[{"value": 1, "value": 2}]}', "duplicate key"),
                (1, '{"kind":"noun","meaning":123}', "nonblank string"),
                (
                    1,
                    '{"kind":"noun","meaning":"123","deprecated":"false"}',
                    "invalid deprecated",
                ),
            )
            for status, entry, message in invalid_entries:
                with self.subTest(entry=entry):
                    result = self.invoke(
                        "glossary",
                        "update",
                        "--glossary-dir",
                        path,
                        "--input-format",
                        "json",
                        "atom",
                        "user",
                        entry=entry,
                    )
                    self.assertEqual(result.returncode, status, result.stderr)
                    self.assertEqual(result.stdout, "")
                    self.assertIn(message, result.stderr)
                    self.assertEqual(entry_snapshot(path), original)

    def test_lookup_project_and_topic(self):
        fixture = ROOT / "e2e" / "fixtures" / "scoped-glossary"
        with tempfile.TemporaryDirectory() as directory:
            project = Path(directory) / "toolbox"
            project.mkdir()
            shutil.copytree(fixture, project / "glossary")
            home = Path(directory) / "home"
            config = home / ".gh-chish-chosh-gloss/config.yaml"
            config.parent.mkdir(parents=True)
            config.write_text(
                "glossary_dir: ../../toolbox/glossary\n", encoding="utf-8"
            )
            child = project / "child"
            child.mkdir()

            def lookup(*args, status=0, cwd=project):
                return self.invoke_with_status(
                    *args, cwd=cwd, status=status, env={"HOME": home}
                )

            self.assertEqual(
                lookup("resolve", "  Authenticated  USER ").stdout, "current_user\n"
            )
            self.assertEqual(
                lookup("resolve", "runner", "--topic", "tooling").stdout,
                "task_runner\n",
            )
            self.assertIn(
                "Tool that runs a project task.",
                lookup("explain", "task_runner", "--topic", "tooling").stdout,
            )
            self.assertIn("ambiguous", lookup("resolve", "runner", status=1).stderr)
            result = lookup(
                "resolve",
                "runner",
                "--glossary-dir",
                "../glossary",
                "--topic",
                "tooling",
                status=1,
                cwd=child,
            )
            self.assertIn("no visible concept", result.stderr)
            self.assertNotIn("task_runner", result.stderr)
            self.assertEqual(
                lookup(
                    "resolve",
                    "--project=toolbox",
                    "runner",
                    "--glossary-dir=../glossary",
                    "--topic=tooling",
                    cwd=child,
                ).stdout,
                "task_runner\n",
            )
            visible = lookup("explain", "current_user").stdout
            self.assertIn("User in the active session", visible)
            limited = lookup("explain", "current_user", "--project", "other").stdout
            self.assertNotIn("User in the active session", limited)
            self.assertLess(limited.index("member:"), limited.index("user: A user"))
            lookup("explain", "current_user", "--topic", "tooling", status=1)
            lookup("explain", "authenticated user", status=1)

            write_entry(
                project / "glossary",
                "concepts/invalid.yaml",
                "meaning: Out-of-project entry\nprojects: [other]\npreferred_expressions: [absent]\n",
            )
            for args in (("validate",), ("resolve", "current_user")):
                self.assertIn("unknown expression", lookup(*args, status=1).stderr)

    def test_lookup_invalid_usage(self):
        for args in (
            ("resolve",),
            ("resolve", "one", "two"),
            ("resolve", "runner", "--topic", "tooling", "--topic=product"),
            ("resolve", "--project", "--topic", "product", "runner"),
            ("explain", "runner", "--unknown"),
            ("explain", "--topic=", "runner"),
        ):
            with self.subTest(args=args):
                result = self.invoke(*args)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertEqual(result.stdout, "")
                self.assertTrue(result.stderr)

    def test_inspection_stats_and_search(self):
        fixture = ROOT / "e2e" / "fixtures" / "scoped-glossary"
        original = entry_snapshot(fixture)
        with tempfile.TemporaryDirectory() as directory:
            base = Path(directory)
            toolbox = base / "toolbox"
            other = base / "other"
            toolbox.mkdir()
            other.mkdir()
            glossary = toolbox / "glossary"
            shutil.copytree(fixture, glossary)

            def inspect(*args, cwd=toolbox, status=0):
                return self.invoke_with_status(*args, cwd=cwd, status=status)

            self.assertEqual(
                inspect("stats", "--glossary-dir", glossary).stdout,
                "Project: toolbox\nAtoms: 3\nCompounds: 1\nExpressions: 3\n"
                "Concepts: 4\nDeprecated entries: 1\n",
            )
            self.assertEqual(
                inspect("stats", "--glossary-dir", glossary, cwd=other).stdout,
                "Project: other\nAtoms: 2\nCompounds: 0\nExpressions: 2\n"
                "Concepts: 3\nDeprecated entries: 1\n",
            )
            self.assertEqual(
                inspect(
                    "stats",
                    "--glossary-dir",
                    glossary,
                    "--project",
                    "toolbox",
                    cwd=other,
                ).stdout,
                "Project: toolbox\nAtoms: 3\nCompounds: 1\nExpressions: 3\n"
                "Concepts: 4\nDeprecated entries: 1\n",
            )
            self.assertEqual(
                inspect(
                    "search",
                    "user",
                    "--glossary-dir",
                    glossary,
                    "--project",
                    "toolbox",
                    cwd=other,
                ).stdout,
                "atom: user\ncompound: current_user\nexpression: current_user\n"
                "expression: user\nconcept: current_user\nconcept: job_runner\n"
                "concept: legacy_user\n",
            )
            self.assertEqual(
                inspect("search", "user", "--glossary-dir", glossary).stdout,
                "atom: user\ncompound: current_user\nexpression: current_user\n"
                "expression: user\nconcept: current_user\nconcept: job_runner\n"
                "concept: legacy_user\n",
            )
            self.assertEqual(
                inspect(
                    "search", "authenticated user", "--glossary-dir", glossary
                ).stdout,
                "concept: current_user\n",
            )
            self.assertEqual(
                inspect(
                    "search", "user", "--deprecated", "--glossary-dir", glossary
                ).stdout,
                "concept: legacy_user\n",
            )
            self.assertEqual(
                inspect("search", "no-such-term", "--glossary-dir", glossary).stdout,
                "",
            )
            hidden = inspect(
                "search", "current_user", "--glossary-dir", glossary, cwd=other
            ).stdout
            self.assertNotIn("compound: current_user", hidden)
            self.assertNotIn("expression: current_user", hidden)
            self.assertEqual(entry_snapshot(glossary), original)

            hidden_only = base / "hidden-only.yaml"
            write_entry(
                hidden_only,
                "atoms/private.yaml",
                "{kind: noun, meaning: Hidden, projects: [another]}\n",
                encoding="utf-8",
            )
            self.assertEqual(
                inspect("stats", "--glossary-dir", hidden_only).stdout,
                "Project: toolbox\nAtoms: 0\nCompounds: 0\nExpressions: 0\n"
                "Concepts: 0\nDeprecated entries: 0\n",
            )

    def test_inspection_invalid_usage_and_invalid_glossary(self):
        invalid = (
            ("stats", "--topic", "tooling"),
            ("stats", "query"),
            ("search",),
            ("search", "   "),
            ("search", "user", "--topic", "tooling"),
            ("search", "one", "two"),
        )
        with tempfile.TemporaryDirectory() as directory:
            broken = Path(directory) / "glossary"
            write_entry(
                broken,
                "expressions/broken.yaml",
                "{parts: [missing], pattern: [noun], "
                "meaning: Broken, allowed_surfaces: ['ts:function']}\n",
                encoding="utf-8",
            )
            for args in invalid:
                with self.subTest(args=args):
                    result = self.invoke(*args, "--glossary-dir", broken)
                    self.assertEqual(result.returncode, 2, result.stderr)
                    self.assertEqual(result.stdout, "")
            for args in (("stats",), ("search", "user")):
                with self.subTest(args=args):
                    result = self.invoke(*args, "--glossary-dir", broken)
                    self.assertEqual(result.returncode, 1, result.stderr)
                    self.assertEqual(result.stdout, "")
                    self.assertIn("unknown part", result.stderr)

    def test_semantic_search_uses_local_ollama_and_visible_expressions(self):
        requests = []

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self):
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(
                    json.dumps(
                        {
                            "models": [
                                {"name": "embeddinggemma:300m", "digest": "a" * 64}
                            ]
                        }
                    ).encode()
                )

            def do_POST(self):
                length = int(self.headers["Content-Length"])
                payload = json.loads(self.rfile.read(length))
                requests.append((self.path, payload))
                vectors = [[1.0] + [0.0] * 767 for _ in payload["input"]]
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(
                    json.dumps(
                        {"model": "embeddinggemma:300m", "embeddings": vectors}
                    ).encode()
                )

            def log_message(self, *_args):
                pass

        server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        self.addCleanup(server.server_close)
        self.addCleanup(thread.join, 2)
        self.addCleanup(server.shutdown)
        endpoint = f"http://127.0.0.1:{server.server_port}"
        fixture = ROOT / "e2e" / "fixtures" / "naming-glossary"
        with tempfile.TemporaryDirectory() as directory:
            project = Path(directory) / "toolbox"
            project.mkdir()
            glossary = project / "glossary"
            shutil.copytree(fixture, glossary)
            cache = Path(directory) / "cache"
            env = {"GH_GLOSS_OLLAMA_URL": endpoint, "GH_GLOSS_CACHE_DIR": cache}

            result = self.invoke(
                "search",
                "find a user",
                "--semantic",
                "--json",
                "--glossary-dir",
                glossary,
                env=env,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            decoded = json.loads(result.stdout)
            self.assertEqual(decoded["input"], "find a user")
            self.assertEqual(len(decoded["matches"]), 5)
            self.assertEqual(
                [path for path, _ in requests], ["/api/embed", "/api/embed"]
            )
            query_payload = requests[0][1]
            document_payload = requests[1][1]
            self.assertEqual(
                query_payload["input"], ["task: search result | query: find a user"]
            )
            self.assertIs(document_payload["truncate"], False)
            embedded = " ".join(document_payload["input"])
            self.assertIn("get_user", embedded)
            self.assertNotIn("get_secret", embedded)
            self.assertEqual(len(list(cache.rglob("*.json"))), 10)

            requests.clear()
            repeated = self.invoke(
                "search",
                "find a user",
                "--semantic",
                "--json",
                "--glossary-dir",
                glossary,
                env=env,
            )
            self.assertEqual(repeated.returncode, 0, repeated.stderr)
            self.assertEqual([path for path, _ in requests], ["/api/embed"])

            requests.clear()
            lexical = self.invoke("search", "user", "--glossary-dir", glossary, env=env)
            self.assertEqual(lexical.returncode, 0, lexical.stderr)
            self.assertEqual(requests, [])

    def test_semantic_search_requires_json_and_does_not_fallback(self):
        with tempfile.TemporaryDirectory() as directory:
            glossary = Path(directory) / "glossary"
            glossary.mkdir()
            for args in (("--semantic",), ("--json",)):
                result = self.invoke(
                    "search", "query", *args, "--glossary-dir", glossary
                )
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertEqual(result.stdout, "")
            result = self.invoke(
                "search",
                "query",
                "--semantic",
                "--json",
                "--glossary-dir",
                glossary,
                env={
                    "GH_GLOSS_OLLAMA_URL": "http://127.0.0.1:1",
                    "GH_GLOSS_CACHE_DIR": Path(directory) / "cache",
                },
            )
            self.assertEqual(result.returncode, 1, result.stderr)
            self.assertEqual(result.stdout, "")
            self.assertIn("Ollama", result.stderr)

    def test_inspection_validates_hidden_entries_before_filtering(self):
        with tempfile.TemporaryDirectory() as directory:
            glossary = Path(directory) / "glossary"
            write_entry(
                glossary,
                "concepts/hidden.yaml",
                "{meaning: Hidden, projects: [other], "
                "preferred_expressions: [missing]}\n",
                encoding="utf-8",
            )
            for args in (("stats",), ("search", "hidden")):
                with self.subTest(args=args):
                    result = self.invoke(
                        *args, "--project", "toolbox", "--glossary-dir", glossary
                    )
                    self.assertEqual(result.returncode, 1, result.stderr)
                    self.assertEqual(result.stdout, "")
                    self.assertIn("unknown expression", result.stderr)

    def test_root_help(self):
        for args in ((), ("--help",)):
            with self.subTest(args=args):
                result = self.invoke(*args)
                self.assertEqual(result.returncode, 0)
                self.assertEqual(result.stderr, "")
                self.assertIn("gh chish-chosh-gloss [command]", result.stdout)
                self.assertIn("advise", result.stdout)
                self.assertIn("advise-batch", result.stdout)
                self.assertIn("generate", result.stdout)

    def test_version_matches_release_config(self):
        config = (ROOT / ".gh-flarebyte.cue").read_text(encoding="utf-8")
        release = config.split("\nrelease:", 1)[1].split("\n}", 1)[0]
        match = re.search(r'^\s*version:\s*"([^"]+)"', release, re.MULTILINE)
        self.assertIsNotNone(match, "Flarebyte release version is missing")
        version = match.group(1)
        result = self.invoke("--version")
        self.assertEqual(result.returncode, 0)
        self.assertEqual(result.stderr, "")
        self.assertEqual(result.stdout, f"gh chish-chosh-gloss {version}\n")

    def test_advice_help(self):
        result = self.invoke("advise", "--help")
        self.assertEqual(result.returncode, 0)
        self.assertEqual(result.stderr, "")
        self.assertIn("gh chish-chosh-gloss advise", result.stdout)
        self.assertIn("--context CONTEXT", result.stdout)

    def test_advice_modes_targets_and_precedence(self):
        fixture = ROOT / "e2e" / "fixtures" / "naming-glossary"
        with tempfile.TemporaryDirectory() as directory:
            project = Path(directory) / "toolbox"
            project.mkdir()
            glossary = project / "glossary"
            shutil.copytree(fixture, glossary)

            def advise(*args, status=0, cwd=project):
                return self.invoke_with_status(*args, cwd=cwd, status=status)

            command = ("advise", "get current user", "--glossary-dir", glossary)
            concise = advise(*command, "--context", "ts", "--surface", "function")
            self.assertEqual(concise.stdout, "getCurrentUser\n")
            self.assertEqual(
                advise(
                    "advise",
                    "fetch user",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "fetchUser\n",
            )
            self.assertEqual(
                advise(
                    "advise",
                    "get user",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "getUser\n",
            )
            self.assertEqual(
                advise(
                    "advise",
                    "authenticated user",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "getCurrentUser\n",
            )
            self.assertEqual(
                advise(
                    "advise",
                    "authenticated user",
                    "--context",
                    "api",
                    "--surface",
                    "route",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "fetch-account\n",
            )
            self.assertEqual(
                advise(
                    "advise",
                    "get current user",
                    "--context",
                    "api",
                    "--surface",
                    "route",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "get-current-user\n",
            )
            self.assertEqual(
                advise(
                    "advise",
                    "get current user",
                    "--context",
                    "sql",
                    "--surface",
                    "column",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "get_current_user\n",
            )
            self.assertEqual(
                advise(
                    "advise",
                    "get user by id",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "getUserById\n",
            )
            explicit = advise(
                "advise",
                "get user",
                "--context",
                "ts",
                "--surface",
                "function",
                "--format",
                "explicit",
                "--glossary-dir",
                glossary,
            ).stdout
            self.assertIn("getUser\n", explicit)
            self.assertIn("Meaning: read a user already in context", explicit)
            self.assertIn("Use get for read data already available", explicit)
            self.assertIn("Alternatives: fetchUser", explicit)

            advice_json = json.loads(
                advise(
                    "advise",
                    "get user",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--json",
                    "--glossary-dir",
                    glossary,
                ).stdout
            )
            self.assertEqual(advice_json["preferred"], "getUser")
            self.assertEqual(advice_json["alternatives"], ["fetchUser"])
            self.assertTrue(advice_json["notes"])
            empty_arrays = json.loads(
                advise(
                    "advise",
                    "get user by id",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--json",
                    "--glossary-dir",
                    glossary,
                ).stdout
            )
            self.assertEqual(empty_arrays["alternatives"], [])
            self.assertTrue(empty_arrays["notes"])
            self.assertEqual(
                advise(
                    "advise",
                    "get user",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--json",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                advise(
                    "advise",
                    "get user",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--json",
                    "--glossary-dir",
                    glossary,
                ).stdout,
            )

    def test_advice_errors_and_project_visibility(self):
        fixture = ROOT / "e2e" / "fixtures" / "naming-glossary"
        with tempfile.TemporaryDirectory() as directory:
            base = Path(directory)
            toolbox = base / "toolbox"
            other = base / "other"
            toolbox.mkdir()
            other.mkdir()
            glossary = toolbox / "glossary"
            shutil.copytree(fixture, glossary)

            def advise(*args, status=0, cwd=toolbox):
                return self.invoke_with_status(*args, cwd=cwd, status=status)

            blocked = advise(
                "advise",
                "get user",
                "--context",
                "api",
                "--surface",
                "route",
                "--glossary-dir",
                glossary,
                status=1,
            )
            self.assertIn("api:route", blocked.stderr)
            hidden = advise(
                "advise",
                "get secret",
                "--context",
                "ts",
                "--surface",
                "function",
                "--glossary-dir",
                glossary,
                status=1,
            )
            self.assertNotIn("get_secret", hidden.stderr)
            self.assertNotIn("Private account holder", hidden.stderr)
            self.assertEqual(
                advise(
                    "advise",
                    "get secret",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--glossary-dir",
                    glossary,
                    cwd=other,
                ).stdout,
                "getSecret\n",
            )
            explicit_project = advise(
                "advise",
                "get secret",
                "--context",
                "ts",
                "--surface",
                "function",
                "--project",
                "toolbox",
                "--glossary-dir",
                glossary,
                cwd=other,
                status=1,
            )
            self.assertNotIn("get_secret", explicit_project.stderr)

            restricted_fixture = Path(directory) / "restricted-counterpart"
            shutil.copytree(fixture, restricted_fixture)
            (restricted_fixture / "atoms/fetch.yaml").write_text(
                (fixture / "atoms/fetch.yaml")
                .read_text(encoding="utf-8")
                .replace(
                    "{kind: verb, meaning: retrieve data remotely}",
                    "{kind: verb, meaning: retrieve data remotely, projects: [other]}",
                ),
                encoding="utf-8",
            )
            restricted_advice = json.loads(
                advise(
                    "advise",
                    "get user",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--json",
                    "--glossary-dir",
                    restricted_fixture,
                ).stdout
            )
            self.assertEqual(restricted_advice["alternatives"], [])
            self.assertFalse(
                any("Use get" in note for note in restricted_advice["notes"])
            )
            ambiguous = advise(
                "advise",
                "runner",
                "--context",
                "ts",
                "--surface",
                "function",
                "--glossary-dir",
                glossary,
                status=1,
            ).stderr
            self.assertIn("ambiguous", ambiguous)
            self.assertNotIn("runner_a", ambiguous)
            self.assertNotIn("runner_b", ambiguous)

            invalid = (
                (
                    (
                        "advise",
                        "get user",
                        "--context",
                        "ts",
                        "--surface",
                        "function",
                        "--topic",
                        "tooling",
                    ),
                    2,
                ),
                (("advise", "get user", "--context", "TS", "--surface", "function"), 2),
                (("advise", "get user", "--context", "ts", "--surface", "route"), 2),
                (
                    (
                        "advise",
                        "get user",
                        "--context",
                        "ts",
                        "--surface",
                        "function",
                        "--format",
                        "xml",
                    ),
                    2,
                ),
                (
                    (
                        "advise",
                        "get user",
                        "--context",
                        "ts",
                        "--surface",
                        "function",
                        "--format",
                        "concise",
                        "--json",
                    ),
                    2,
                ),
                (
                    (
                        "advise",
                        "get user",
                        "--context",
                        "ts",
                        "--surface",
                        "function",
                        "--format",
                        "concise",
                        "--format",
                        "explicit",
                    ),
                    2,
                ),
                (
                    (
                        "advise",
                        "get user",
                        "--context",
                        "ts",
                        "--surface",
                        "function",
                        "extra",
                    ),
                    2,
                ),
                (("advise", "user get", "--context", "ts", "--surface", "function"), 1),
                (
                    (
                        "advise",
                        "unlisted phrase",
                        "--context",
                        "ts",
                        "--surface",
                        "function",
                    ),
                    1,
                ),
            )
            for args, status in invalid:
                with self.subTest(args=args):
                    result = advise(*args, "--glossary-dir", glossary, status=status)
                    self.assertEqual(result.stdout, "")

    def test_generate_targets_order_scope_and_failures(self):
        fixture = ROOT / "e2e" / "fixtures" / "naming-glossary"
        with tempfile.TemporaryDirectory() as directory:
            toolbox = Path(directory) / "toolbox"
            other = Path(directory) / "other"
            toolbox.mkdir()
            other.mkdir()
            glossary = toolbox / "glossary"
            shutil.copytree(fixture, glossary)

            def generate(*args, status=0, cwd=toolbox):
                return self.invoke_with_status(*args, cwd=cwd, status=status)

            targets = "ts:function,api:route,sql:column"
            self.assertEqual(
                generate(
                    "generate",
                    "get current user",
                    "--surfaces",
                    targets,
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "ts:function  getCurrentUser\napi:route    get-current-user\n"
                "sql:column   get_current_user\n",
            )
            self.assertEqual(
                generate(
                    "generate",
                    "get current user",
                    "--surfaces",
                    "sql:column,ts:function,api:route",
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "sql:column   get_current_user\nts:function  getCurrentUser\n"
                "api:route    get-current-user\n",
            )
            self.assertEqual(
                generate(
                    "generate",
                    "authenticated user",
                    "--surfaces",
                    targets,
                    "--glossary-dir",
                    glossary,
                ).stdout,
                "ts:function  getCurrentUser\napi:route    get-current-user\n"
                "sql:column   get_current_user\n",
            )
            blocked = generate(
                "generate",
                "create account",
                "--surfaces",
                "ts:function,api:route",
                "--glossary-dir",
                glossary,
                status=1,
            )
            self.assertIn("api:route", blocked.stderr)
            scoped_out = generate(
                "generate",
                "get secret",
                "--surfaces",
                "ts:function",
                "--glossary-dir",
                glossary,
                status=1,
            )
            self.assertNotIn("get_secret", scoped_out.stderr)
            self.assertEqual(
                generate(
                    "generate",
                    "get secret",
                    "--surfaces",
                    "ts:function",
                    "--project",
                    "other",
                    "--glossary-dir",
                    glossary,
                    cwd=toolbox,
                ).stdout,
                "ts:function  getSecret\n",
            )
            no_common = generate(
                "generate",
                "split only",
                "--surfaces",
                "ts:function,sql:column",
                "--glossary-dir",
                glossary,
                status=1,
            )
            self.assertIn("no single visible preferred expression", no_common.stderr)
            self.assertEqual(no_common.stdout, "")
            for surfaces in (
                "",
                "ts:function,",
                ",ts:function",
                "ts:function,ts:function",
                "ts:unknown",
                "TS:function",
                "ts:function:extra",
            ):
                with self.subTest(surfaces=surfaces):
                    result = generate(
                        "generate",
                        "get current user",
                        "--surfaces",
                        surfaces,
                        "--glossary-dir",
                        glossary,
                        status=2,
                    )
                    self.assertEqual(result.stdout, "")
            for args in (
                ("generate", "get user"),
                ("generate", "get user", "--surfaces", "ts:function", "extra"),
                (
                    "generate",
                    "get user",
                    "--surfaces",
                    "ts:function",
                    "--surfaces",
                    "api:route",
                ),
                (
                    "generate",
                    "get user",
                    "--surfaces",
                    "ts:function",
                    "--topic",
                    "tooling",
                ),
            ):
                with self.subTest(args=args):
                    result = generate(*args, "--glossary-dir", glossary, status=2)
                    self.assertEqual(result.stdout, "")

    def test_advise_batch_json_order_empty_and_errors(self):
        fixture = ROOT / "e2e" / "fixtures" / "naming-glossary"
        with tempfile.TemporaryDirectory() as directory:
            project = Path(directory) / "toolbox"
            project.mkdir()
            glossary = project / "glossary"
            shutil.copytree(fixture, glossary)

            def batch(payload, *args, status=0):
                result = self.invoke(
                    "advise-batch",
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--json",
                    *args,
                    "--glossary-dir",
                    glossary,
                    cwd=project,
                    entry=payload,
                )
                self.assertEqual(result.returncode, status, result.stderr)
                if status:
                    self.assertEqual(result.stdout, "")
                else:
                    self.assertEqual(result.stderr, "")
                return result

            payload = '["get user", "fetch user", "get user"]'
            result = batch(payload)
            self.assertTrue(result.stdout.endswith("\n"))
            actual = json.loads(result.stdout)
            expected = [
                json.loads(
                    self.invoke_with_status(
                        "advise",
                        phrase,
                        "--context",
                        "ts",
                        "--surface",
                        "function",
                        "--json",
                        "--glossary-dir",
                        glossary,
                        cwd=project,
                    ).stdout
                )
                for phrase in ("get user", "fetch user", "get user")
            ]
            self.assertEqual(actual, expected)
            self.assertEqual(batch("[]").stdout, "[]\n")
            scoped = json.loads(batch('["get secret"]', "--project", "other").stdout)
            self.assertEqual(scoped[0]["preferred"], "getSecret")
            hidden = batch('["get secret"]', status=1)
            self.assertIn("item 0", hidden.stderr)

            bad_glossary = Path(directory) / "bad.yaml"
            write_entry(
                bad_glossary,
                "expressions/broken.yaml",
                "{parts: [missing], pattern: [noun], "
                "meaning: Broken, allowed_surfaces: ['ts:function']}\n",
                encoding="utf-8",
            )
            invalid_empty = self.invoke(
                "advise-batch",
                "--context",
                "ts",
                "--surface",
                "function",
                "--json",
                "--glossary-dir",
                bad_glossary,
                cwd=project,
                entry="[]",
            )
            self.assertEqual(invalid_empty.returncode, 1, invalid_empty.stderr)
            self.assertEqual(invalid_empty.stdout, "")
            self.assertIn("unknown part", invalid_empty.stderr)

            failure = batch('["get user", "get widget"]', status=1)
            self.assertIn("item 1", failure.stderr)
            self.assertEqual(failure.stdout, "")
            for malformed in (
                "",
                '{"phrase":"get user"}',
                "null",
                '[["get user"]]',
                '["get user", null]',
                '["get user", 4]',
                '["get user"] {}',
                '["get user"] {',
            ):
                with self.subTest(malformed=malformed):
                    result = batch(malformed, status=2)
                    self.assertEqual(result.stdout, "")
            invalid_invocations = (
                (),
                ("--context", "ts"),
                ("--context", "TS", "--surface", "function"),
                ("--context", "ts", "--surface", "function", "phrase"),
                (
                    "--context",
                    "ts",
                    "--surface",
                    "function",
                    "--format",
                    "explicit",
                ),
            )
            for args in invalid_invocations:
                with self.subTest(args=args):
                    result = self.invoke(
                        "advise-batch",
                        *args,
                        "--glossary-dir",
                        glossary,
                        cwd=project,
                        entry=payload,
                    )
                    self.assertEqual(result.returncode, 2, result.stderr)
                    self.assertEqual(result.stdout, "")

    def test_unknown_command(self):
        result = self.invoke("unknown")
        self.assertEqual(result.returncode, 2)
        self.assertEqual(result.stdout, "")
        self.assertIn('unknown command or flag "unknown"', result.stderr)


if __name__ == "__main__":
    unittest.main()
