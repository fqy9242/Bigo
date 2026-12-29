"""Offline checks: no requests are sent to Bigo or external AI services."""
import contextlib
import io
import json
import os
from pathlib import Path
import unittest
from unittest.mock import Mock, patch

import requests

import bigo_wrong_book as tool


BOOKS = [{"id": 1, "name": "系统本", "isDefault": True, "reminderEmail": "private"},
         {"id": 5, "name": "默认导入", "isImportDefault": True},
         {"id": 27, "name": "冲刺刷题", "reminderEnabled": True}]
ITEM = {"id": 816, "wrongBookId": 27, "title": "求原函数", "nextReviewAt": "2027-01-08"}


def response(data, code=200):
    r = Mock(status_code=200)
    r.json.return_value = {"code": code, "message": "hidden-upstream-detail", "data": data}
    return r


class WrongBookTests(unittest.TestCase):
    def setUp(self):
        env = patch.dict(os.environ, {"BIGO_TOKEN": "local-test-token"}, clear=True)
        env.start()
        self.addCleanup(env.stop)
        transport = patch.object(requests, "request")
        self.request = transport.start()
        self.addCleanup(transport.stop)

    def run_cli(self, args, expected=0, post=None):
        self.request.reset_mock()
        self.request.side_effect = [response({"id": 3}), response(BOOKS), post]
        out = io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(out):
            code = tool.main(args)
        self.assertEqual(code, expected, out.getvalue())
        self.assertNotIn("local-test-token", out.getvalue())
        self.assertNotIn("hidden-upstream-detail", out.getvalue())
        for call in self.request.call_args_list:
            self.assertTrue(call.args[1].startswith(tool.BASE + "/"))
            self.assertEqual(call.kwargs["headers"]["Authorization"], "Bearer local-test-token")
            self.assertFalse(call.kwargs["allow_redirects"])
        return out.getvalue()

    def test_select_exact_target_and_fail_closed(self):
        with self.assertRaises(ValueError):
            tool.choose_book(BOOKS + [dict(BOOKS[2], id=28)], name="冲刺刷题")
        for flags in [[], ["--book", "冲刺"], ["--book-id", "99"],
                      ["--book", "冲刺刷题", "--book-id", "1"],
                      ["--book-id", "1", "--import-default"]]:
            with self.subTest(flags=flags):
                self.run_cli(["add", *flags, "--text", "题", "--apply"], expected=1)
                self.assertEqual(self.request.call_count, 2)
        os.environ["BIGO_WRONG_BOOK_ID"] = "1"
        self.assertEqual(tool.choose_book(BOOKS)["id"], 1)
        self.assertEqual(tool.choose_book(BOOKS, name="冲刺刷题")["id"], 27)
        self.assertEqual(tool.choose_book(BOOKS, import_default=True)["id"], 5)
        with self.assertRaises(ValueError):
            tool.choose_book(BOOKS, book_id=99)

    def test_list_and_dry_run_never_post(self):
        result = self.run_cli(["books"])
        self.assertNotIn("private", result)
        self.assertEqual(len(json.loads(result)["books"]), 3)
        result = self.run_cli(["add", "--book", "冲刺刷题", "--text", "测试"])
        self.assertTrue(json.loads(result)["dryRun"])
        self.assertEqual(json.loads(result)["book"]["id"], 27)
        self.assertEqual([c.args[0] for c in self.request.call_args_list], ["GET", "GET"])

    def test_text_only_is_real_multipart(self):
        message = r"求 $\int \cot x\,dx$。"
        result = self.run_cli(["add", "--book", "冲刺刷题", "--text", message, "--apply"],
                              post=response({"reply": "已刷新", "createdItems": [ITEM]}))
        call = self.request.call_args
        self.assertEqual(call.args, ("POST", tool.BASE + "/wrong-books/27/ai-add"))
        req = requests.Request(*call.args, files=call.kwargs["files"]).prepare()
        self.assertIn("multipart/form-data; boundary=", req.headers["Content-Type"])
        self.assertIn(b'name="message"', req.body)
        self.assertIn(message.encode(), req.body)
        self.assertEqual(json.loads(result)["reply"], "已刷新")

    def test_images_and_limits(self):
        fake = Mock(st_size=123)
        with patch.object(Path, "stat", return_value=fake), patch.object(Path, "is_file", return_value=True), \
                patch.object(Path, "read_bytes", return_value=b"mock-image"):
            args = ["add", "--book-id", "27", "--image", "a.jpg", "--image", "b.png", "--apply"]
            self.run_cli(args, post=response({"createdItems": [ITEM]}))
            parts = self.request.call_args.kwargs["files"]
            self.assertEqual([p[0] for p in parts], ["message", "files", "files"])
            fake.st_size = 8 * 1024**2 + 1
            self.run_cli(args, expected=1)
            self.assertEqual(self.request.call_count, 2)
            self.run_cli(args + ["--image", "c.png"] * 5, expected=1)
            self.assertEqual(self.request.call_count, 2)

    def test_linked_does_not_mark_wrong(self):
        ids = {"bankId": 42, "questionId": 318}
        args = ["add", "--book-id", "27", "--bank-id", "42", "--question-id", "318", "--apply"]
        self.run_cli(args, post=response(dict(ITEM, **ids)))
        self.assertEqual(self.request.call_args.args, ("POST", tool.BASE + "/wrong-books/27/items"))
        self.assertEqual(self.request.call_args.kwargs["json"], ids)
        self.run_cli(args, expected=1, post=response(dict(ITEM, bankId=42, questionId=319)))
        self.assertEqual(self.request.call_count, 3)

    def test_unconfirmed_receipt_or_error_never_retries(self):
        args = ["add", "--book-id", "27", "--text", "测试", "--apply"]
        for result in [requests.Timeout(), response(None, 401), response(None, 500),
                       response({"createdItems": [dict(ITEM, wrongBookId=1)]}),
                       response({"createdItems": []}), response({"createdItems": [ITEM, ITEM]})]:
            with self.subTest(result=result):
                self.assertIn("查回", self.run_cli(args, expected=1, post=result))
                self.assertEqual(self.request.call_count, 3)

    def test_missing_token_stops_before_any_request(self):
        del os.environ["BIGO_TOKEN"]
        self.run_cli(["books"], expected=1)
        self.request.assert_not_called()


if __name__ == "__main__":
    unittest.main()
