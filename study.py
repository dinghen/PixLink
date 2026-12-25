"""Offline study cards with read-only Git suggestions."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time
import webbrowser

ROOT = Path(__file__).resolve().parent
BANK = ROOT / "testdata" / "acceptance"


def pages():
    text = (ROOT / "docs/cards.md").read_text(encoding="utf-8")
    result = {}
    for block in text.split("\n## ")[1:]:
        card = block.split('\n<a id=', 1)[0].strip()
        key = card.split()[0]
        if key in result:
            raise ValueError(f"重复任务 {key}")
        result[key] = card
    return result


def current():
    log = (ROOT / "docs/progress.md").read_text(encoding="utf-8")
    match = re.search(r"^当前任务[ \t]+([A-Z][0-9.]+)[ \t]*$", log, re.M)
    if not match:
        raise ValueError("请在 docs/progress.md 中写一行「当前任务 G1.1」或直接给卡号。")
    return match[1]


def command(args, **options):
    return subprocess.run(args, cwd=ROOT, **options).returncode


def field(card, name):
    prefix = f"- **{name}**　"
    for line in card.splitlines():
        if line.startswith(prefix):
            return line[len(prefix):]
    raise ValueError(f"{card.split()[0]} 缺少「{name}」")


def subject(card):
    return field(card, "提交建议").strip("`")


# Also review the following observation when the implementation is ready.
FOLLOW_UP = {"G2.1": "G2.2", "G4.2": "G5", "C1": "C2", "L5": "L6",
             "U3": "U4", "P1": "P2"}


def git_output(*args):
    proc = subprocess.run(["git", "--no-optional-locks", *args], cwd=ROOT,
                          capture_output=True, encoding="utf-8", errors="replace")
    if proc.returncode:
        raise ValueError(proc.stderr.strip() or "Git 未返回结果")
    return proc.stdout


def next_card(key, cards):
    link = re.search(r"\*\*下一卡\*\*　\[(.*?)\]", cards[FOLLOW_UP.get(key, key)])
    return link[1] if link else None


def suggested(cards):
    saved = current()
    try:
        recent = git_output("log", "-5", "--format=%s").splitlines()
    except (OSError, ValueError):
        return saved
    if saved not in cards:
        return saved
    keys = list(cards)
    by_title = {subject(card): key for key, card in cards.items()}
    key = None
    for message in recent:
        if message.startswith(("docs(study):", "test(study):")):
            continue
        key = by_title.get(message)
        break
    if key and keys.index(key) >= keys.index(saved):
        candidate = next_card(key, cards)
        if candidate:
            print(f"按最近匹配提交建议续学 {candidate}，进度记录仍为 {saved}。")
            return candidate
    return saved


def excerpt(card):
    """Keep examples tied to the actual offline acceptance tests."""
    match = re.search(r"\[测试\]\(\.\./(.+?)\)", card)
    ranges = field(card, "读行")
    if not match and ranges == "-":
        return "", []
    if not match or not ranges or ranges == "-":
        raise ValueError(f"{card.split()[0]} 测试链接和读行不匹配")
    path = (ROOT / match[1]).resolve()
    if BANK.resolve() not in path.parents or path.name != card.split()[0] + "_test.go":
        raise ValueError("测试链接超出本卡范围")
    source = path.read_text(encoding="utf-8").splitlines()
    lines = []
    for part in ranges.split(","):
        start, _, end = part.partition("-")
        first, last = int(start), int(end or start)
        if not 1 <= first <= last <= len(source):
            raise ValueError(f"{path.name} 读行超出范围，请更新卡片")
        lines.extend([n, source[n - 1].expandtabs(2)] for n in range(first, last + 1))
    return match[1], lines


def show_card(key, cards, full=False):
    card = cards[key]
    print(card.splitlines()[0], "\n")
    for name in ("场景", "链路", "先猜"):
        print(name, field(card, name))
    if not full:
        print(f"\n猜一句就够了。分步练习用 python study.py {key} --focus，纸笔对照用 --full。")
        return
    print("\n提示", field(card, "提示"))
    path, lines = excerpt(card)
    if path:
        print(path)
        for number, line in lines:
            print(f"{number:3}  {line}")
    for name in ("读法", "起手", "止步", "第一步", "速查", "验收", "判断", "依据", "依赖"):
        if f"- **{name}**　" in card:
            print(name, field(card, name).replace("`", ""))
    follow = FOLLOW_UP.get(key)
    upcoming = next_card(key, cards)
    handoff = f"完成后发给 AI「验收 {key}」"
    if follow:
        handoff += f" · AI 一并核对 {follow}"
    if upcoming:
        handoff += f" · 下一卡 {upcoming}"
    print("\n" + handoff)
    print("\n换例", field(card, "换例"))
    print("核对", field(card, "核对"))


OBSERVE = {"G0", "L0", "U5", "R1", "R2", "P3", "X1", *FOLLOW_UP.values()}


def focus_data(cards, key):
    deck = {}
    for number, card in cards.items():
        title, _, info = card.splitlines()[:3]
        minutes = re.search(r"(\d+) 分钟", info)
        path, lines = excerpt(card)
        anchor, targets = None, []
        if lines:
            origin, evidence = field(card, "定位").split("/")
            anchor, targets = int(origin), [int(n) for n in evidence.split(",")]
            if anchor in targets or not {anchor, *targets} <= {n for n, _ in lines}:
                raise ValueError(f"{number} 的定位行未包含在片段中")
        item = {name: field(card, name).replace("`", "") for name in (
            "场景", "链路", "先猜", "提示", "读法", "起手", "止步", "第一步",
            "速查", "验收", "判断", "依据", "换例", "核对")}
        item.update(title=title, section=info.split(" · ")[1], test=path, lines=lines,
                    anchor=anchor, targets=targets,
                    minutes=int(minutes[1]) if minutes else None,
                    kind="观察" if number in OBSERVE else "实作",
                    follow=FOLLOW_UP.get(number), next=next_card(number, cards))
        deck[number] = item
    return {"deck": deck, "suggested": key}


def focus_page(cards, key, directory=None):
    # Keep the URL stable across launches. The browser stores all personal notes.
    if directory is None:
        base = Path(os.environ.get("LOCALAPPDATA") or Path.home() / ".local" / "share")
        token = hashlib.sha256(os.path.normcase(str(ROOT)).encode()).hexdigest()[:12]
        directory = base / "PixLinkStudy" / token
    directory.mkdir(parents=True, exist_ok=True)
    path = directory / "focus.html"
    template = (ROOT / "testdata/study.html").read_text(encoding="utf-8")
    data = json.dumps(focus_data(cards, key), ensure_ascii=False).replace("<", "\\u003c")
    with tempfile.NamedTemporaryFile("w", encoding="utf-8", dir=directory, delete=False) as tmp:
        tmp.write(template.replace("__STUDY_DATA__", data))
    for attempt in range(6):
        try:
            os.replace(tmp.name, path)
            break
        except PermissionError:
            if attempt == 5:
                raise
            time.sleep(0.02 * (attempt + 1))
    return path


def image_check(env):
    proc = subprocess.run(["go", "list", "-mod=readonly", "-deps", "./cmd"], cwd=ROOT,
                          env=env, capture_output=True, encoding="utf-8", errors="replace")
    if proc.returncode:
        print("U1 · 无法核对 cmd 依赖，实际解码能力待验证。")
        return
    missing = sorted({"image/png", "image/gif", "image/jpeg"} - set(proc.stdout.splitlines()))
    if missing:
        print("U1 · 入口风险 · cmd 依赖中未见", *missing)
        print("测试自己导入了这些格式。请在普通进程用预制图片另验，暂不判定入口通过。")
    else:
        print("U1 · cmd 可见三种格式依赖。实际请求仍待单独核对。")


def source_path(path):
    # Only suggest ordinary source files. Exclude tests, local config and outputs.
    if not re.fullmatch(r"[\w./ -]+", path) or path.startswith("/") or ".." in path.split("/"):
        return False
    if set(path.split("/")) & {"testdata", "node_modules", "dist", "vendor", "tests", "__tests__"}:
        return False
    if path.endswith("_test.go") or ".test." in path or ".spec." in path:
        return False
    return (path in {"go.mod", "go.sum", ".dockerignore", "Dockerfile",
                     "mediahub-web/Dockerfile", "mediahub-web/package.json",
                     "mediahub-web/package-lock.json", "mediahub-web/default.conf",
                     "deploy/compose.yaml", "deploy/Dockerfile.api",
                     "deploy/Dockerfile.shorturl", "deploy/config/mediahub.yaml",
                     "deploy/config/shorturl.yaml", "deploy/.env.example",
                     "sql/migrations/001_url_map_unique_indexes.sql"}
            or path.endswith(("/Dockerfile", "/.dockerignore"))
            or path.endswith((".go", ".proto", ".sql", ".ts", ".js", ".vue", ".css", ".html")))


def preview_paths(scope, examples):
    root_files = {"go.mod", "go.sum", ".dockerignore", "Dockerfile",
                  "mediahub-web/Dockerfile", "mediahub-web/package.json",
                  "mediahub-web/package-lock.json", "mediahub-web/default.conf",
                  "deploy/compose.yaml", "deploy/Dockerfile.api",
                  "deploy/Dockerfile.shorturl", "deploy/config/mediahub.yaml",
                  "deploy/config/shorturl.yaml", "deploy/.env.example",
                  "sql/migrations/001_url_map_unique_indexes.sql"}
    paths = [path for item in examples for path in item.split()]
    paths.extend(item for item in scope.split() if item in root_files)
    if not paths and (scope.startswith(("docs/", "testdata/")) or source_path(scope)):
        paths = [scope]
    return list(dict.fromkeys(paths))


def commit_plan(key, card, *, verify=False):
    scope, *example = re.findall(r"`([^`]+)`", field(card, "Git 范围"))
    title = subject(card)
    print("\nGit · type(scope): 中文描述本次行为 · 学习者验收后执行")
    if not re.fullmatch(r"[a-z]+\([a-z0-9-]+\): [\w /、-]+", title):
        raise ValueError("提交主题格式异常，请检查 docs/cards.md")
    material = scope.startswith(("docs/", "testdata/"))
    if material or key == "P2":
        print("观察或回归无需单独提交。以下命令仅供单独保存本卡改动时参考。")
    try:
        status = git_output("status", "--porcelain=v1", "-z", "-uall", "--no-renames",
                            "--", *scope.split())
    except (OSError, ValueError):
        print("无法读取 Git，以下仅为路径示例。")
        status = ""
    paths = []
    to_add = []
    blocked = []
    for record in filter(None, status.split("\0")):
        state, path = record[:2], record[3:]
        if material:
            if path != scope or not re.fullmatch(r"[\w./-]+", path):
                continue
        elif not source_path(path):
            continue
        if state not in {"??", " M", "M ", "A ", " D", "D "}:
            blocked.append(path)
        else:
            paths.append(path)
            if state[1] != " ":
                to_add.append(path)
    if blocked:
        print("存在部分暂存、冲突或其他特殊状态，暂停生成整文件命令。", *blocked)
        print("git diff 看尚未暂存的改动，git diff --cached 看已暂存的改动。提交主题", title)
        return 2
    primary = scope.split()[0]
    if not paths:
        try:
            latest = git_output("log", "-5", "--format=%s").splitlines()
        except (OSError, ValueError):
            latest = []
        if title in latest:
            print("最近提交中已有本卡主题，当前范围无新改动，无需重复提交。")
            return 0
        print(f"暂无候选改动。以下仅为示例，写完后用 python study.py {key} --git 刷新。")
        paths = preview_paths(scope, example)
        to_add = paths
        if material:
            if paths != [scope] or not re.fullmatch(r"[\w./-]+", scope) or ".." in scope.split("/"):
                raise ValueError("材料路径异常")
        elif not all(source_path(p) for p in paths):
            raise ValueError("提交示例需指定具体源码文件")
    else:
        if not any(p == primary or p.startswith(primary + "/") for p in paths):
            print(f"注意：{primary} 尚无改动，下面的文件可能属于其他卡。先核对归属。")
        if verify:
            for flags in ([], ["--cached"]):
                if command(["git", "--no-optional-locks", "diff", *flags, "--check", "--", *paths]):
                    print("Git 差异检查未通过，暂停生成提交命令。提交主题", title)
                    return 1
        if not material:
            print("确认整份文件都属于本卡。检查报错时停止，其他文件的暂存保持不变。")
    files = " ".join(f'"{path}"' for path in paths)
    if to_add:
        print("git add --", *(f'"{path}"' for path in to_add))
    print(f"git diff --cached --check -- {files}")
    print(f"git diff --cached --stat -- {files}")
    print(f'git commit --only -m "{title}" -- {files}')
    print("git status -sb")
    return 0


def check(key, card, race):
    link = re.search(r"\[测试\]\(\.\./(.+?)\)", card)
    if not link:
        print(key, "由 AI 另行复核，本卡没有自动化 Go 检查。")
        return None
    test = ROOT / link[1]
    if not test.is_file():
        print("测试文件缺失", test)
        return 2
    args = ["go", "test", "-mod=readonly", "-count=1", "-timeout=30s", "-v"]
    names = re.findall(r"^func (Test\w+)\(", test.read_text(encoding="utf-8"), re.M)
    if not names:
        print("该卡没有测试函数。")
        return 2
    args.append("-run=^(" + "|".join(names) + ")$")
    if race:
        args.append("-race")
    env = dict(os.environ, GOWORK="off", GOPROXY="off", GIN_MODE="release")
    print(f"\n[{key}] {link[1]}", flush=True)
    if key in ("G0", "R2"):
        args.append(str(test))
    else:
        package = test.parent.relative_to(BANK)
        target = ROOT / package
        if not target.is_dir():
            print(f"准备阶段 · {package} 尚未创建。先确定本卡的包和接口。")
            return 2
        files = {str(target / "zz_mediahub_study_test.go"): str(test)}
        if key in ("G4.2", "U2", "U4"):
            files[str(target / "zz_mediahub_adapter_test.go")] = str(BANK / "upload_adapter.go")
        if any(Path(p).exists() for p in files):
            print("验收文件名与现有文件冲突，未覆盖。")
            return 2
        # Close the temporary file before Go opens it on Windows.
        fd, overlay = tempfile.mkstemp(prefix="mediahub-study-", suffix=".json")
        try:
            with os.fdopen(fd, "w", encoding="utf-8") as out:
                json.dump({"Replace": files}, out)
            args += ["-overlay=" + overlay, "./" + package.as_posix()]
            result = run_go(args, env, names)
            if key == "U1" and result == 0:
                image_check(env)
            return result
        finally:
            os.unlink(overlay)
    return run_go(args, env, names)


def run_go(args, env, names):
    proc = subprocess.run(args, cwd=ROOT, env=env, stdout=subprocess.PIPE,
                          stderr=subprocess.STDOUT, encoding="utf-8", errors="replace")
    print(proc.stdout.rstrip())
    started = set(re.findall(r"^=== RUN   (Test\w+)$", proc.stdout, re.M))
    if not started.intersection(names):
        print("未进入目标测试。检查签名、包、Go 缓存和依赖，详见 docs/interfaces.md。")
        return 2
    if proc.returncode:
        print("测试未通过。核对报错与本卡判据，环境故障不算行为红灯。")
        return 1
    passed = set(re.findall(r"^--- PASS: (Test\w+) ", proc.stdout, re.M))
    missing = set(names) - (started & passed)
    if missing:
        print("未发现目标测试的通过记录。", *sorted(missing))
        return 2
    return 0


def main():
    parser = argparse.ArgumentParser(description="按卡学习、AI 验收和只读 Git 建议。")
    parser.add_argument("task", nargs="?", help="任务编号，默认按进度与最近提交建议续学")
    actions = parser.add_mutually_exclusive_group()
    actions.add_argument("--list", action="store_true", help="按推荐顺序列出任务")
    actions.add_argument("--full", action="store_true", help="展开本卡读法、验收与换例答案")
    actions.add_argument("--focus", action="store_true", help="打开离线分步练习，默认恢复上次位置")
    actions.add_argument("--find", metavar="词", help="搜索卡片和 API，如 Logrus")
    actions.add_argument("--quick", metavar="词", help="只显示对应的速查示例")
    actions.add_argument("--git", action="store_true", help="只读检查本卡差异并刷新提交命令")
    actions.add_argument("--check", action="store_true", help="只检查所选任务")
    actions.add_argument("--through", action="store_true", help="依次检查至本卡，首次失败即停")
    parser.add_argument("--race", action="store_true", help="额外打开 Go 竞态检测")
    args = parser.parse_args()
    if args.race and not (args.check or args.through):
        parser.error("--race 需要 --check 或 --through")
    cards = pages()
    if args.quick:
        topics = (ROOT / "docs/quick.md").read_text(encoding="utf-8").split("\n## ")[1:]
        matches = [t for t in topics if args.quick.casefold() in t.splitlines()[0].casefold()]
        if not matches:
            matches = [t for t in topics if args.quick.casefold() in t.casefold()]
        if not matches:
            print("速查没有命中。可用 --find 搜索全部任务卡。")
            return 1
        for topic in matches[:2]:
            print(topic.strip())
        for topic in matches[2:]:
            print("另见", topic.splitlines()[0])
        return 0
    if args.list or args.find is not None:
        hits = 0
        for card in cards.values():
            if args.list or args.find.casefold() in card.casefold():
                print(card.splitlines()[0])
                if args.find:
                    print(" ", next(s for s in card.splitlines() if "**速查**" in s).split("　", 1)[1])
                hits += 1
        if not hits:
            print("没有匹配。试试任务编号或更短的 API 名。")
        return 0 if hits else 1
    resume = suggested(cards) if not args.task or args.focus else None
    key = (args.task or resume).upper()
    if key not in cards:
        parser.error("未知任务，查看 --list。分卡请用完整编号，如 G1.1。")
    card = cards[key]
    if args.focus:
        path = focus_page(cards, resume)
        url = path.as_uri() + ("#" + key if args.task else "")
        print("离线练习", url)
        if not webbrowser.open(url):
            print("浏览器未自动打开，请复制上方地址。")
            return 2
        return 0
    if args.git:
        print(card.splitlines()[0])
        return commit_plan(key, card, verify=True)
    if not args.check and not args.through:
        show_card(key, cards, full=args.full)
        return 0
    if args.through:
        selected = list(cards)[:list(cards).index(key)+1]
    else:
        selected = [key]
    manual = []
    for task in selected:
        result = check(task, cards[task], args.race)
        if result is None:
            manual.append(task)
        elif result:
            print("先定位这一处" if result == 2 else "回看判据", field(cards[task], "起手" if result == 2 else "读法"))
            return result
    if len(manual) == len(selected):
        return 2
    print(f"自动检查通过 {len(selected)-len(manual)} 项。AI 另查真实入口和未覆盖项，学习者决定是否提交。")
    if manual:
        print("未自动验收", *manual)
    if args.through:
        print("运行练习仓库常规回归", flush=True)
        return command(["go", "test", "-mod=readonly", "-count=1", *(["-race"] if args.race else []), "./..."],
                       env=dict(os.environ, GOWORK="off", GOPROXY="off"))
    return 0


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        if hasattr(stream, "reconfigure") and not stream.isatty():
            stream.reconfigure(encoding="utf-8", newline="\n")
    try:
        sys.exit(main())
    except (OSError, ValueError) as error:
        print(f"准备失败 · {error}", file=sys.stderr)
        sys.exit(2)
