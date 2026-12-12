#!/usr/bin/env python3
"""Offline Project Harness inspector for Unix and Python 3.11+."""
import argparse
from fnmatch import fnmatchcase
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import sys
import tomllib

HOME = Path(__file__).resolve().parent
PROFILE = "5c9dd0179d5e6b5542962175efe415a488149b16"
PROFILE_DIGEST = "77870d618ef9d4ffd6c6953365001f2f327d77921a4d28d59c78fc32f3f596e7"
LIMIT = 1024 * 1024
STATES = {"pass": "подтверждено", "fail": "расхождение", "unknown": "не проверено",
          "decision": "нужно решение", "na": "не применимо"}

# One evidence request per composite question, in the pinned handbook order.
RECHECK = (
    "проверить область и обязательные правила на реальном поручении",
    "пройти от инструкции к workflow на одном запросе",
    "сверить карту слоя с проектной документацией",
    "проверить недоступные пути и реестр в свежем checkout",
    "сверить индекс Git и фактическое игнорирование тестовых путей",
    "проверить потребителей прежних зон перед удалением",
    "сравнить справку и поведение целей, включая недоступные операции",
    "сопоставить вызовы Make из CI, скриптов и документации",
    "проверить независимость setup и worktree-setup в изоляции",
    "найти объявленные входы worktree без значений конфигурации",
    "повторить подготовку с локальной настройкой и другим lockfile",
    "проверить диагностику пустого и подготовленного checkout",
    "проверить порядок check и test, отказ, сборку и границы clean",
    "подтвердить эффективный hooksPath и точку установки",
    "проследить фактическую цепочку до скриптов и тестов",
    "проверить частичный staging и отказ commit-msg",
    "прогнать Git-фикстуры с локальным remote и сверить SHA и пути",
    "проверить отказ при недоступном или исчезнувшем обязательном тесте",
    "сравнить Markdown-only и изменение исходников",
    "проверить блокировку при несовместимых зависимостях",
    "связать CI и сборку с деревом кандидата",
    "сверить права и назначение ролей во всех рантаймах",
    "получить результаты пробного запуска ролей",
    "проверить происхождение и результат SkillsX verify",
    "сопоставить каталог с выбранными сценариями и стеком",
    "проверить содержание стандартов и правила связи тестов",
    "сверить применимость разделов и альтернативные пути",
    "проверить маршруты команды и агента в контексте задачи",
    "подтвердить трекер, предметные входы и метки",
    "сверить версию, документы и находки setup-workflows",
    "сопоставить workflow с допуском по риску, двумя раундами и check-release",
    "подтвердить владельца, окружения и критерии приёмки",
    "проверить пример выпуска с раздельными доказательствами стадий",
    "сверить источник дизайна, версию спецификации и результат линтера",
    "согласовать применимость возможностей по модулям",
)


def encode(data):
    return json.dumps(data, sort_keys=True, ensure_ascii=False, separators=(",", ":"), allow_nan=False)


def digest(data):
    return hashlib.sha256(encode(data).encode()).hexdigest()


def unique(pairs):
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("duplicate key")
    return result


def decode(raw):
    return json.loads(raw, object_pairs_hook=unique)


def handbook():
    files = ["audit.md", "skills.md", "templates/agent-layer/.agents/.gitignore",
             "capabilities/design.md"]
    for pattern in ("base/*.md", "templates/codex-agents/*.toml"):
        files.extend(str(p.relative_to(HOME)) for p in sorted(HOME.glob(pattern)))
    texts = {p: (HOME / p).read_text(encoding="utf-8") for p in files}
    if digest(texts) != PROFILE_DIGEST:
        raise ValueError("unrecognized handbook revision")
    questions = []
    for line, text in enumerate(texts["audit.md"].partition("## План следующих действий")[0].splitlines(), 1):
        if text.startswith("- [ ] "):
            questions.append({"id": f"A{len(questions)+1:02}", "source": f"audit.md:{line}",
                              "question": text[6:]})
        elif text.startswith("  ") and questions and text.strip():
            questions[-1]["question"] += " " + text.strip()
    targets = re.findall(r"^\| `([\w-]+)` \|", texts["base/makefile.md"], re.M)
    roles = [tomllib.loads(v) for k, v in texts.items() if k.endswith(".toml")]
    skills = []
    group = "required"
    for line, text in enumerate(texts["skills.md"].splitlines(), 1):
        if text.startswith("## Одобренные"):
            group = "scenario" if "сценария" in text else "stack"
        match = re.match(r"^- \[([^]]+)\]\(https://github.com/([^/]+/[^/]+)/blob/(.+)/SKILL.md\)", text)
        if match:
            name, repo, tail = match.groups()
            ref, path = tail.split("/skills/", 1) if "/skills/" in tail else tail.split("/", 1)
            if "/skills/" in tail:
                path = "skills/" + path
            skills.append((group, name, repo, ref, path, line))
    if (len(questions), len(set(targets)), len(roles), len(skills)) != (35, 12, 5, 54):
        raise ValueError("unsupported handbook")
    return texts, questions, targets, roles, skills


class Snapshot:
    """Open selected files relative to a pinned directory, without following links."""
    def __init__(self, root):
        self.root = root
        self.entries = {}
        self.cache = {}
        self.remaining = 12 * LIMIT

    def __enter__(self):
        self.fd = os.open(self.root, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
        return self

    def __exit__(self, *_):
        os.close(self.fd)

    def read(self, path, directory=False, listing=False):
        if path in self.cache:
            return self.cache[path]
        parts = path.split("/")
        if any(s in ("", ".", "..") for s in parts):
            raise ValueError("unsafe path")
        fd = os.dup(self.fd)
        try:
            for part in parts[:-1]:
                child = os.open(part, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=fd)
                os.close(fd)
                fd = child
            info = os.stat(parts[-1], dir_fd=fd, follow_symlinks=False)
            mode = info.st_mode
            if directory:
                if not stat.S_ISDIR(mode):
                    raise ValueError()
                value = []
                if listing:
                    sub = os.open(parts[-1], os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=fd)
                    try:
                        with os.scandir(sub) as scan:
                            for item in scan:
                                if len(value) >= 256:
                                    raise ValueError()
                                value.append(item.name)
                        value.sort()
                    finally:
                        os.close(sub)
            else:
                if not stat.S_ISREG(mode) or info.st_nlink != 1 or info.st_size > min(LIMIT, self.remaining):
                    raise ValueError()
                handle = os.open(parts[-1], os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=fd)
                with os.fdopen(handle, "rb") as stream:
                    if not os.path.samestat(info, os.fstat(handle)):
                        raise ValueError()
                    data = stream.read(info.st_size + 1)
                    if len(data) != info.st_size or info.st_mtime_ns != os.fstat(handle).st_mtime_ns:
                        raise ValueError()
                    self.remaining -= len(data)
                    value = data.decode("utf-8")
            self.entries[path] = {"mode": mode, "digest": digest(value)}
        except FileNotFoundError:
            self.entries[path] = {"error": "missing"}
            value = None
        except (ValueError, OSError):
            self.entries[path] = {"error": "unsupported"}
            value = None
        finally:
            os.close(fd)
        self.cache[path] = value
        return value


def make_facts(raw):
    """Literal unconditional declarations only. Never expand Make expressions."""
    targets, conditional, depth, dynamic = {}, set(), 0, False
    join = ""
    for n, line in enumerate(raw.splitlines(), 1):
        if not join:
            start = n
        line = join + line
        if line.endswith("\\"):
            join = line[:-1] + " "
            continue
        join = ""
        if line.startswith("\t"):
            continue
        line = line.partition("#")[0].strip()
        if re.match(r"(?:override\s+)?(?:define|ifeq|ifneq|ifdef|ifndef)\b", line):
            depth += 1
            continue
        if re.match(r"(?:endif|endef)\b", line):
            depth = max(0, depth - 1)
            continue
        if re.match(r"(?:-?include|sinclude)\b", line) or re.search(r"\$[({]eval\b", line):
            dynamic = True
        left, colon, right = line.partition(":")
        if not colon or right.startswith(("=", ":=")) or "=" in left:
            continue
        if not re.fullmatch(r"[\w./ \t-]+", left):
            dynamic = True
            continue
        for name in left.split():
            if depth:
                conditional.add(name)
            else:
                targets.setdefault(name, start)
    return targets, conditional, dynamic or bool(join or depth)


def markdown_lines(raw):
    fence = None
    for n, line in enumerate(raw.splitlines(), 1):
        match = re.match(r"^ {0,3}(`{3,}|~{3,})", line)
        if match:
            mark = match.group(1)
            if fence is None:
                fence = mark
            elif mark.startswith(fence):
                fence = None
        elif not fence and not line.startswith(("    ", "\t")):
            yield n, line


def ignored(raw, filename):
    """Only flat patterns for a directory and an immediate child."""
    zone, name = filename.split("/")
    parent = child = False
    for line in raw.splitlines():
        if not line or line.startswith("#"):
            continue
        if len(line) > 256 or not re.fullmatch(r"!?/?[\w.*-]+(?:/[\w.*-]*)?", line) or "**" in line:
            return None
        pattern = line.removeprefix("!").removeprefix("/")
        flag = not line.startswith("!")
        if "/" not in pattern.rstrip("/") and fnmatchcase(zone, pattern.rstrip("/")):
            parent = flag
        if (fnmatchcase(filename, pattern) if "/" in pattern else
                not line.lstrip("!").startswith("/") and fnmatchcase(name, pattern)):
            child = flag
    return parent or child


def findings(s, book, runtime, frontend):
    texts, questions, targets, roles, skills = book
    rows = []

    def add(q, key, state, path, fact, line=None):
        rows.append({"audit": questions[q-1]["id"], "id": key, "state": state,
                     "path": path, "line": line, "fact": fact})

    def presence(q, key, path, directory=False):
        raw = s.read(path, directory)
        state = "pass" if raw is not None else (
            "fail" if s.entries[path].get("error") == "missing" else "unknown")
        add(q, key, state, path, {"pass": "путь найден", "fail": "путь отсутствует",
                                  "unknown": "тип, доступ или лимит чтения"}[state])
        return raw

    root = presence(1, "ROOT.01", "AGENTS.md")
    layer = presence(3, "LAYER.01", ".agents/AGENTS.md")
    ignore = presence(5, "LAYER.02", ".agents/.gitignore")
    for zone in ("local", "tmp", "work", "prompts", "scripts", "skills"):
        presence(4, "zone." + zone, ".agents/" + zone, True)
    for zone in ("local", "tmp", "work"):
        presence(5, "readme." + zone, f".agents/{zone}/README.md")
    if ignore is not None:
        same = ignore.splitlines() == texts["templates/agent-layer/.agents/.gitignore"].splitlines()
        add(5, "ignore.template", "pass" if same else "unknown", ".agents/.gitignore",
            "совпадает с образцом для локальных путей и README" if same else
            "иные правила, нужна проверка Git на тестовых путях")
        for zone, sample in (("local", "example.env"), ("work", "example.md"), ("tmp", "example.log"),
                             ("prompts", "example.md"), ("scripts", "example.py")):
            for name in (sample, "README.md"):
                expected = name == sample and zone in ("local", "work", "tmp")
                actual = ignored(ignore, zone + "/" + name)
                state = "unknown" if actual is None else "pass" if actual == expected else "decision"
                add(5, f"ignore.{zone}.{name}", state, ".agents/.gitignore",
                    f"{zone}/{name} · ожидается " + ("ignore" if expected else "видимость") +
                    " в правилах слоя, проверить также индекс и внешние исключения")
    for i, name in enumerate(("ARCHITECTURE", "CODING_STANDARDS", "TESTING")):
        presence(26, f"DOC.{2*i+1:02}", "docs/" + name + ".md")
    for name in ("workflows", "agents", "agents/workflows", "domain", "modules"):
        presence(27, "docs." + name, "docs/" + name, True)
    for name in ("domain", "issue-tracker"):
        presence(29, "matt." + name, "docs/agents/" + name + ".md")

    for label, src, content in [("root", "AGENTS.md", root), ("layer", ".agents/AGENTS.md", layer)]:
        seen = set()
        for n, line in markdown_lines(content or ""):
            for link in re.findall(r"(?:\]\(|`)((?:docs/|\.agents/)[\w./-]{1,196}\.md)(?=[#)`])", line):
                if link in seen or ".." in link or "//" in link or len(link) > 200 or len(seen) >= 100:
                    continue
                seen.add(link)
                if label == "layer" and "](" + link in line:
                    continue
                dest = link
                if dest not in s.entries and not re.fullmatch(r"docs/(?:agents/)?workflows/[\w-]+\.md", dest):
                    continue
                exists = s.read(dest) is not None
                status = "pass" if exists else ("fail" if s.entries[dest].get("error") == "missing" else "unknown")
                add(28, "route." + label + "." + link, status, src, "указатель на " + dest, n)

    # Root Makefile is the handbook contract, independently of local invocation.
    raw = s.read("Makefile")
    declared, conditional, dynamic = make_facts(raw or "")
    for name in targets:
        state = ("pass" if name in declared else "unknown" if
                 s.entries["Makefile"].get("error") == "unsupported" or name in conditional or dynamic else "fail")
        add(7, "MAKE." + name, state, "Makefile",
            {"pass": "цель объявлена", "unknown": "проверить условную или вычисляемую цель",
             "fail": "нет объявления цели"}[state], declared.get(name))
    for i, line in enumerate((raw or "").splitlines(), 1):
        if line.startswith("\t") and re.search(r"\$[({]MAKE[)}]", line):
            add(8, "make.delegate", "unknown", "Makefile", "вложенный вызов Make", i)
            break
    for p in (".githooks", ".husky"):
        for hook in ("pre-commit", "commit-msg", "pre-push"):
            path = p + "/" + hook
            text = s.read(path)
            if text is not None:
                add(14, path, "unknown", path, "найден файл, подтвердить активную цепочку")
                for i, line in enumerate(text.splitlines(), 1):
                    if line.lstrip().startswith("#"):
                        continue
                    match = re.search(r"scripts/checks/[a-zA-Z0-9_][\w.-]*", line)
                    if match:
                        dest = match[0]
                        status = "pass" if s.read(dest) is not None else "unknown"
                        add(15, "hook.ref." + p.lstrip(".") + "." + hook, status, path, "упоминание " + dest, i)
                        break
    presence(15, "checks.dir", "scripts/checks", True)
    for path in (".github/workflows", ".gitlab-ci.yml"):
        if s.read(path, path.startswith(".github")) is not None:
            add(21, "ci." + path, "unknown", path, "проверить задания и запуск на дереве кандидата")

    role_dir = ".codex/agents"
    files = s.read(role_dir, True, True)
    if runtime == "codex" or files is not None:
        if runtime == "auto":
            add(22, "runtime", "decision", role_dir, "найдена конфигурация Codex, подтвердить набор рантаймов")
        parsed = {}
        incomplete = s.entries[role_dir].get("error") == "unsupported"
        for filename in files or []:
            if not filename.endswith(".toml"):
                continue
            if not re.fullmatch(r"[a-zA-Z0-9_-]+\.toml", filename):
                incomplete = True
                continue
            path = role_dir + "/" + filename
            try:
                cfg = tomllib.loads(s.read(path) or "")
                if not isinstance(cfg.get("name"), str):
                    raise ValueError()
                parsed.setdefault(cfg["name"], []).append((path, cfg))
            except (ValueError, RecursionError):
                incomplete = True
                add(22, "invalid." + filename, "unknown", path, "проверить TOML и имя")
        for role in roles:
            name = role["name"]
            prefix = "ROLE." + name
            matches = parsed.get(name, [])
            if len(matches) != 1:
                status = "unknown" if not matches and incomplete else "fail"
                add(22, prefix + ".file", status, role_dir,
                    "повтор имени" if matches else "определение не найдено")
                continue
            path, cfg = matches[0]
            add(22, prefix + ".file", "pass", path, "имя найдено")
            mode = cfg.get("sandbox_mode")
            status = "pass" if mode == role["sandbox_mode"] else "unknown" if mode is None else "fail"
            add(22, prefix + ".mode", status, path, "ожидается " + role["sandbox_mode"])
            same = all(cfg.get(k) == role[k] for k in ("model", "model_reasoning_effort"))
            add(22, prefix + ".model", "pass" if same else "decision", path,
                "совпадает с образцом" if same else "сохранить локальный выбор или принять новый образец?")
    else:
        add(22, "runtime", "decision", role_dir, "уточнить поддерживаемые рантаймы")

    registry = ".agents/skills.registry.json"
    raw = presence(4, "LAYER.17", registry)
    if s.read("skills-lock.json") is not None:
        add(24, "skills.manager", "decision", "skills-lock.json", "уточнить владельца установки")
    if raw is not None:
        try:
            reg = decode(raw)
            if (not isinstance(reg, dict) or type(reg.get("version")) is not int or reg["version"] != 1
                    or any(not isinstance(reg.get(k), dict) for k in ("sources", "skills", "agents", "categories"))
                    or any(not isinstance(v, dict) for v in reg["skills"].values())):
                raise ValueError()
        except (ValueError, RecursionError):
            add(24, "registry", "unknown", registry, "не удалось прочесть реестр v1")
        else:
            for group, name, repo, ref, path, line in skills:
                entry = reg["skills"].get(path.split("/")[-1])
                state = "fail" if group == "required" else "decision"
                fact = "нет обязательного ID" if group == "required" else "уточнить применимость"
                if entry is not None:
                    source = entry.get("source")
                    origin = (reg["sources"].get(source["id"]) if isinstance(source, dict)
                              and isinstance(source.get("id"), str) else None)
                    urls = {f"https://github.com/{repo}", f"git@github.com:{repo}"}
                    if (isinstance(origin, dict) and isinstance(origin.get("url"), str)
                            and origin["url"].removesuffix(".git") in urls and source.get("path") == path):
                        state, fact = "pass", "ID, репозиторий и путь совпадают"
                        if origin.get("ref") != ref:
                            state, fact = "decision", "сверить иной ref или pin зависимости"
                    else:
                        state, fact = "decision", "ID найден, проверить отличие источника"
                add(25, "SK." + name, state, registry, f"{group} · skills.md:{line} · {fact}")

    for path in ("docs/workflows/change-delivery.md", "docs/workflows/delivery.md",
                 "docs/agents/workflows/delivery.md", "docs/agents/workflows/review.md"):
        content = s.read(path)
        if content is not None:
            for signal, pattern in [("release", "check-release"), ("review", r"(?:two|два|двух|2)[ -]+(?:review |ревью )?(?:round|раунд)")]:
                match = re.search(pattern, content, re.I)
                add(31, signal + "." + path, "unknown", path,
                    ("упоминание " if match else "нет явного маркера ") + signal,
                    content[:match.start()].count("\n") + 1 if match else None)

    for path in ("package.json", "go.mod", "Cargo.toml", "pyproject.toml", "index.html",
                 "pnpm-workspace.yaml", "Package.swift", "packages/web/package.json"):
        content = s.read(path)
        if content is not None:
            add(35, "signal." + path, "unknown", path, "признак стека, уточнить область")
            if path.endswith("package.json"):
                try:
                    package = decode(content)
                    for library in ("react", "next", "vue", "svelte", "astro", "@angular/core"):
                        if any(isinstance(package.get(k), dict) and library in package[k]
                               for k in ("dependencies", "devDependencies")):
                            add(35, f"ui.{path}.{library}", "unknown", path, "зависимость " + library)
                except (ValueError, RecursionError, AttributeError):
                    add(35, "manifest." + path, "unknown", path, "проверить манифест")
    if frontend == "yes":
        presence(34, "DESIGN.02", "DESIGN.md")
    elif frontend == "no":
        add(34, "DESIGN.01", "na", "--frontend no", "явно исключено")
    else:
        found = s.read("DESIGN.md") is not None
        add(34, "DESIGN.01", "decision", "DESIGN.md", ("найден" if found else "не подтверждён")
            + " · подтвердить наличие frontend")
    return rows


def load_json(path):
    with open(path, "rb") as stream:
        raw = stream.read(4 * LIMIT + 1)
    if len(raw) > 4 * LIMIT:
        raise ValueError()
    return decode(raw.decode("utf-8"))


def evidence(path, snapshot):
    """Import summaries, never trust repository-supplied execution results as gates."""
    if not path:
        return []
    envelope = load_json(path)
    if not isinstance(envelope, dict) or set(envelope) != {"snapshot", "reports"}:
        raise ValueError()
    reports = envelope["reports"]
    if not isinstance(reports, dict) or not reports or set(reports) - {"skillsx", "setup-workflows"}:
        raise ValueError()
    output = []
    for name in sorted(reports):
        item = reports[name]
        if not isinstance(item, dict):
            raise ValueError()
        result = item.get("result")
        valid = (isinstance(result, dict) and isinstance(result.get("findings"), list)
                 and isinstance(item.get("version"), str) and bool(item["version"])
                 and type(item.get("exit")) is int and envelope["snapshot"] == snapshot)
        if valid:
            count = len(result["findings"])
            if name == "skillsx":
                valid = (result.get("ok") is (count == 0) and item["exit"] == int(count > 0)
                         and isinstance(result.get("warnings"), list))
            else:
                status = result.get("status")
                valid = (isinstance(status, str) and isinstance(result.get("documents"), list)
                         and isinstance(result.get("skills"), list)
                         and {"ready": 0, "needs-attention": 1, "invalid-inventory": 2}.get(status) == item["exit"]
                         and (status == "ready") == (count == 0))
        fact = "не совпадает снимок или формат отчёта"
        if valid:
            fact = f"внешний отчёт · находок {count}, код {item['exit']}"
            if name == "skillsx":
                fact += f", предупреждений {len(result['warnings'])}"
            else:
                fact += f", документов {len(result['documents'])}"
        output.append({"audit": "A24" if name == "skillsx" else "A30", "id": "external." + name,
                       "path": "--evidence", "state": "unknown", "fact": fact,
                       "line": None, "acceptedFormat": valid, "digest": digest(item)})
    return output


def inspect(root, runtime="auto", frontend="auto", external=None):
    book = handbook()
    with Snapshot(root) as s:
        rows = findings(s, book, runtime, frontend)
    with Snapshot(root) as check:
        findings(check, book, runtime, frontend)
    if s.entries != check.entries:
        raise ValueError("unstable input")
    scope = {"runtime": runtime, "frontend": frontend}
    snapshot = digest([scope, s.entries])
    rows.extend(evidence(external, snapshot))
    for q in book[1]:
        subset = [r for r in rows if r["audit"] == q["id"]]
        states = {r["state"] for r in subset}
        # Only A04 is fully answered by file presence. Never certify behavior from text.
        if "fail" in states:
            state = "fail"
        elif "decision" in states:
            state = "decision"
        elif q["id"] == "A04" and states == {"pass"}:
            state = "pass"
        elif states == {"na"}:
            state = "na"
        else:
            state = "unknown"
        q["state"] = state
        q["next"] = {"unknown": RECHECK[int(q["id"][1:])-1],
                     "fail": "сверить расхождение с принятым решением проекта",
                     "decision": "уточнить применимость или локальное решение",
                     "pass": "пути найдены", "na": "исключено параметрами"}[state]
    return {"schema": 1, "engine": "0.1.0", "policy": PROFILE, "policyDigest": PROFILE_DIGEST,
            "snapshot": snapshot, "scope": scope, "inputs": s.entries, "audit": book[1],
            "facts": rows}


def markdown(report):
    print(f"# Project Harness · {report['policy'][:7]}\n\nСнимок входов `{report['snapshot']}`")
    print("\nСравнение с руководством. Код проекта, Git, CI и рантаймы не запускались.")
    for q in report["audit"]:
        print(f"\n### {q['id']} · {STATES[q['state']]} · {q['source']}\n\n{q['question']}\n")
        for r in report["facts"]:
            if r["audit"] == q["id"]:
                line = f":{r['line']}" if r["line"] else ""
                print(f"- `{r['id']}` · {STATES[r['state']]} · `{r['path']}{line}` · {r['fact']}")
        print("\n" + q["next"])


def brief(report, previous=None, limit=4096):
    def index(data):
        return {r["id"]: r for r in data["audit"] + data["facts"]}

    current = index(report)
    old = {}
    if previous is not None:
        for k in ("schema", "engine", "policyDigest", "scope"):
            if report[k] != previous[k]:
                raise ValueError("incompatible reports")
        old = index(previous)
    out = {k: report[k] for k in ("schema", "snapshot", "policy", "policyDigest", "scope")}
    if previous is not None:
        out["changedInputs"] = sum(
            report["inputs"].get(k) != previous["inputs"].get(k)
            for k in report["inputs"].keys() | previous["inputs"].keys())
    changes = []
    for key in sorted(current.keys() | old.keys()):
        row = current.get(key)
        if row == old.get(key) or (not old and row["state"] in ("pass", "na")):
            continue
        if row is None:
            changes.append({"id": key, "state": "removed"})
        else:
            changes.append({k: row[k] for k in ("id", "state", "path", "line", "fact", "source", "next") if k in row})
    order = ["fail", "decision", "unknown", "pass", "na", "removed"]
    changes.sort(key=lambda r: (order.index(r["state"]), "fact" not in r))
    out.update(changes=[], omitted=len(changes))
    for row in changes:
        out["changes"].append(row)
        out["omitted"] -= 1
        if len(encode(out).encode()) + 1 > limit:
            out["changes"].pop()
            out["omitted"] += 1
            break
    if len(encode(out).encode()) + 1 > limit:
        raise ValueError("limit")
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    view = commands.add_parser("inspect")
    view.add_argument("root")
    view.add_argument("--runtime", choices=["auto", "codex"], default="auto")
    view.add_argument("--frontend", choices=["auto", "yes", "no"], default="auto")
    view.add_argument("--format", choices=["markdown", "json"], default="markdown")
    view.add_argument("--evidence")
    compact = commands.add_parser("brief")
    compact.add_argument("--changed-since")
    compact.add_argument("--limit-bytes", type=int, default=4096)
    explain = commands.add_parser("explain")
    explain.add_argument("id")
    for cmd in (compact, explain):
        cmd.add_argument("--report", required=True)
    args = parser.parse_args()
    try:
        if args.command == "inspect":
            report = inspect(args.root, args.runtime, args.frontend, args.evidence)
            if args.format == "markdown":
                markdown(report)
                return 0
            result = report
        else:
            report = load_json(args.report)
            if report["schema"] != 1:
                raise ValueError()
            if args.command == "brief":
                old = load_json(args.changed_since) if args.changed_since else None
                result = brief(report, old, args.limit_bytes)
            else:
                selected = [r for r in report["facts"] if args.id in (r["id"], r["audit"])]
                group = selected[0]["audit"] if selected else args.id
                result = {"snapshot": report["snapshot"], "facts": selected,
                          "audit": next(q for q in report["audit"] if q["id"] == group)}
        print(encode(result))
        return 0
    except (OSError, ValueError, TypeError, KeyError, AttributeError, IndexError, RecursionError, StopIteration):
        print("Недоступный или изменившийся вход, несовместимый отчёт, ID или лимит.", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
