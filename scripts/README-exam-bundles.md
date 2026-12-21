# 年度真题导入工具

`exam_bank_bundle.py` 使用 Python 标准库校验经过核对的数据，并生成 MySQL 脚本；本身不读取密钥、不连接数据库、不调用 AI。

## 数据格式

顶层包含 `version: 1`、`marker`（唯一导入批次）、`ownerUserId`、`expectedBankCount`、`expectedQuestionCount` 和 `banks`。

每个题库包含 `name`、`subjectName`、`categoryName` 和 `questions`。每道题包含连续的 `number`、`type`、Markdown 格式的 `title`、`chapter`、`options` 数组、`answer` 和 `analysis`。判断题固定按 True/False（或正确/错误）排列，答案使用 `true`/`false`；单选答案使用原始选项字母。题图需事先镜像，图示代码需先渲染成 PNG。

使用 OSS 等现有存储时，顶层 `assets` 提供每张镜像图的 `sha256` 和永久 HTTPS `url`。题目中的图片必须与这份清单逐个匹配，拒绝带临时签名参数的图片链接。

## 校验及生成

```powershell
python scripts/exam_bank_bundle.py bundle.json
python scripts/exam_bank_bundle.py bundle.json --mode plan --output dry-run.sql
python scripts/exam_bank_bundle.py bundle.json --mode plan --apply --output apply.sql
python scripts/exam_bank_bundle.py bundle.json --mode verify --output verify.sql
python scripts/exam_bank_bundle.py bundle.json --mode rollback --apply --output rollback.sql
python -m unittest discover -s scripts -p test_exam_bank_bundle.py -v
```

先在独立数据库副本验证 dry-run、正式导入、幂等重跑及回滚，再备份正式数据库并执行。SQL 应使用 UTF-8 输入，禁止使用 mysql 的 `--force`，遇错必须中止。

## 行为

- 一次事务新增年度题库，不覆盖原题库和历史作答。
- 题库默认私有；已有科目和分类按所属用户复用。
- 同批次同内容重跑不重复创建；部分导入、重名及内容被编辑均中止。
- 每库逐字段核对摘要，包含题干、选项顺序、答案、解析、题型、章节及题号。
- 逐题通过独立语句写入同一事务；不会把整套题干编译进一个大型存储过程，避免小内存数据库的解析内存峰值。
- 回滚仅删除本批次创建且内容未变的题库；只要产生作答、错题、笔记、试卷、每日任务或题库会话，就会中止回滚。
- 不自动清理题图文件，避免删除其他题库已复用的图片。
- 网页答案必须核对选项内容，不能只比字母；范文和翻译属于参考答案，不是唯一答案。
