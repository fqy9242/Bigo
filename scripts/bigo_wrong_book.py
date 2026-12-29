"""向指定的 Bigo 错题本录入外部题或题库原题。用法见 docs/wrong-book-api.md。"""
import argparse
import json
import os
from pathlib import Path
import sys

import requests


BASE = "https://bigo.codeflux.top/api/v1"
MIME = {".jpg": "jpeg", ".jpeg": "jpeg", ".png": "png", ".webp": "webp", ".gif": "gif"}


class ApiError(Exception):
    pass


def api(method, path, **kwargs):
    token = os.environ.get("BIGO_TOKEN", "").strip()
    if not token or not token.isascii() or not token.isprintable() or any(c.isspace() for c in token):
        raise ApiError("请在本地配置 BIGO_TOKEN，值只填令牌，不含 Bearer 前缀")
    try:
        response = requests.request(
            method, BASE + path, headers={"Authorization": "Bearer " + token},
            allow_redirects=False, timeout=(10, 600 if path.endswith("/ai-add") else 30),
            **kwargs,
        )
        if not 200 <= response.status_code < 300:
            raise ApiError(f"HTTP {response.status_code}")
        body = response.json()
    except (requests.RequestException, ValueError) as exc:
        raise ApiError("请求或响应异常：" + type(exc).__name__) from None
    if not isinstance(body, dict) or "code" not in body:
        raise ApiError("响应格式不符合 Bigo API")
    if body["code"] == 401:
        raise ApiError("登录已失效，请在本地更新 BIGO_TOKEN")
    if body["code"] != 200:
        # 上游 AI 的原始错误可能带有密钥或请求信息，不直接输出。
        msg = str(body.get("message", ""))
        known = ("没有识别到", "题图保存失败", "AI 错题格式错误", "错题本不存在或无权限",
                 "请输入错题内容", "题目不存在", "参数错误", "AI 服务未初始化")
        reason = next((s for s in known if s in msg), "请检查权限、参数或服务状态")
        code = body["code"] if type(body["code"]) is int else "未知"
        raise ApiError(f"Bigo code={code}：{reason}")
    return body.get("data")


def positive(value):
    n = int(value)
    if n <= 0:
        raise ValueError("ID 必须为正整数")
    return n


def choose_book(books, name=None, book_id=None, import_default=False):
    if name is not None:
        name = name.strip()
        if not name:
            raise ValueError("错题本名称不能为空")
    if import_default and (name is not None or book_id is not None):
        raise ValueError("指定错题本时不要同时选择默认导入本")
    if not import_default and name is None and book_id is None:
        try:
            book_id = positive(os.environ.get("BIGO_WRONG_BOOK_ID", ""))
        except ValueError:
            raise ValueError("请用 --book 或 --book-id 指定目标，或明确选择 --import-default") from None
    matches = [b for b in books
               if (name is None or b.get("name") == name)
               and (book_id is None or b.get("id") == book_id)
               and (not import_default or b.get("isImportDefault") is True)]
    if len(matches) != 1 or type(matches[0].get("id")) is not int or matches[0]["id"] <= 0:
        raise ValueError("目标本不存在、重名或名称和 ID 不一致；请先用 books 核对，不会换本")
    return matches[0]


def build_request(args, book_id):
    linked = args.bank_id is not None or args.question_id is not None
    if linked:
        if not args.bank_id or not args.question_id or args.image or args.text is not None or args.text_file:
            raise ValueError("关联原题须同时提供题库和题目 ID，不能混用文字或图片")
        return f"/wrong-books/{book_id}/items", {
            "json": {"bankId": args.bank_id, "questionId": args.question_id}}
    if len(args.image) > 6:
        raise ValueError("每次最多 6 张图片")
    message = args.text or ""
    if args.text_file:
        message = Path(args.text_file).read_text(encoding="utf-8-sig")
    if not message.strip() and not args.image:
        raise ValueError("请提供 --text、--text-file 或 --image")
    parts = [("message", (None, message.strip(), "text/plain; charset=utf-8"))]
    size = len(message.encode("utf-8"))
    for index, filename in enumerate(args.image, 1):
        p = Path(filename)
        ext = p.suffix.lower()
        if ext not in MIME or not p.is_file() or not 0 < p.stat().st_size <= 8 * 1024**2:
            raise ValueError("只接受 0 到 8 MiB 之间的 JPEG、PNG、WebP、GIF 图片")
        data = p.read_bytes()
        size += len(data)
        parts.append(("files", (f"question-{index}{ext}", data, "image/" + MIME[ext])))
    if size > 49 * 1024**2:  # 给 multipart 边界、文件名及头部预留空间
        raise ValueError("请拆分请求，文件及文字合计最多 49 MiB")
    return f"/wrong-books/{book_id}/ai-add", {"files": parts}


def public_book(book):
    return {key: book.get(key) for key in
            ("id", "name", "isImportDefault", "isDefault", "reminderEnabled", "reminderDays")}


def receipt(book_id, data, payload):
    if not isinstance(data, dict):
        raise ApiError("写入返回格式异常")
    linked = payload.get("json")
    items = [data] if linked else data.get("createdItems")
    if not isinstance(items, list) or len(items) != 1:
        raise ApiError("返回的错题数量不是 1，可能已有多条记录")
    for item in items:
        if (not isinstance(item, dict) or item.get("wrongBookId") != book_id
                or type(item.get("id")) is not int or item["id"] <= 0
                or not isinstance(item.get("title"), str) or not item["title"].strip()):
            raise ApiError("回执中的目标本、错题 ID 或题干异常")
        if linked and any(item.get(k) != v for k, v in linked.items()):
            raise ApiError("回执中的题库或题目 ID 不一致")
    keep = ("id", "wrongBookId", "bankId", "questionId", "title", "type", "options",
            "answer", "analysis", "nextReviewAt", "useOriginalImage")
    return {"reply": data.get("reply"), "items": [
        {k: item.get(k) for k in keep} for item in items]}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    commands = parser.add_subparsers(dest="action", required=True)
    commands.add_parser("books", help="列出当前账号可选错题本")
    add = commands.add_parser("add", help="默认预检；--apply 才提交", allow_abbrev=False)
    add.add_argument("--book", help="完整本名，区分大小写")
    add.add_argument("--book-id", type=positive, help="目标错题本 ID")
    add.add_argument("--import-default", action="store_true", help="明确选择默认导入本")
    source = add.add_mutually_exclusive_group()
    source.add_argument("--text", help="题干、选项、正确答案和错因")
    source.add_argument("--text-file", help="UTF-8 文本文件，适合多行公式")
    add.add_argument("--image", action="append", default=[], help="题图路径，可重复")
    add.add_argument("--bank-id", type=positive)
    add.add_argument("--question-id", type=positive)
    add.add_argument("--apply", action="store_true", help="实际录入；外部题将调用 Bigo AI")
    args = parser.parse_args(argv)
    try:
        me = api("GET", "/auth/me")
        if not isinstance(me, dict) or not me.get("id"):
            raise ApiError("无法确认当前账号")
        books = api("GET", "/wrong-books")
        if not isinstance(books, list) or not all(isinstance(b, dict) for b in books):
            raise ApiError("错题本列表异常")
        out = {"userId": me["id"]}
        if args.action == "books":
            out["books"] = [public_book(b) for b in books]
        else:
            book = choose_book(books, args.book, args.book_id, args.import_default)
            path, payload = build_request(args, book["id"])
            out.update(book=public_book(book), path=path, dryRun=not args.apply)
            if args.apply:
                try:
                    data = api("POST", path, **payload)
                    out.update(receipt(book["id"], data, payload))
                except ApiError as exc:
                    raise ApiError(f"{exc}。目标 bookId={book['id']}，请查回核对，不自动重发") from None
        print(json.dumps(out, ensure_ascii=False, indent=2))
        return 0
    except (ApiError, ValueError, OSError) as exc:
        print(str(exc), file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
