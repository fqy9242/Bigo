"""Validate an exam bundle and emit transactional, owner-isolated MySQL scripts.

This tool deliberately has no database credentials and never connects itself.
Generated apply SQL defaults to a rolled-back dry run. Use --apply only after
reviewing the plan and taking a database backup. Re-running an unchanged bundle
is a no-op; modified banks, partial imports and name collisions abort.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
from urllib.parse import urlsplit


FIELDS = ('question_title', 'question_type', 'question_chapter',
          'question_options_json', 'question_analysis', 'correct_answer', 'sort_no')


def compact(value):
    return json.dumps(value, ensure_ascii=False, separators=(',', ':'))


def text(value):
    if not isinstance(value, str) or '\0' in value or '\x1f' in value:
        raise ValueError('Invalid text or reserved control character')
    return value


def quote(value):
    # Each generated script explicitly enables NO_BACKSLASH_ESCAPES. LaTeX
    # backslashes then remain literal, and SQL quotes are escaped by doubling.
    return "'" + text(str(value)).replace("'", "''") + "'"


def values(question):
    return [question['title'], question['type'], question['chapter'],
            compact(question['options']), question['analysis'],
            question['answer'], str(question['number'])]


def bank_digest(bank):
    digests = [hashlib.sha256('\x1f'.join(values(q)).encode('utf-8')).hexdigest()
               for q in bank['questions']]
    return hashlib.sha256(''.join(digests).encode()).hexdigest()


def validate(bundle):
    if bundle.get('version') != 1:
        raise ValueError('Unsupported bundle version')
    if not isinstance(bundle.get('ownerUserId'), int) or bundle['ownerUserId'] <= 0:
        raise ValueError('A positive ownerUserId is required')
    if not re.fullmatch(r'[a-z0-9][a-z0-9-]{4,39}', bundle.get('marker', '')):
        raise ValueError('Invalid import marker')
    banks = bundle.get('banks', [])
    if not banks or bundle.get('expectedBankCount') != len(banks):
        raise ValueError('Unexpected bank count')
    approved_images = set()
    if 'assets' in bundle:
        seen_hashes = set()
        for asset in bundle['assets']:
            url = urlsplit(asset['url'])
            if (not re.fullmatch('[0-9a-f]{64}', asset['sha256']) or asset['sha256'] in seen_hashes
                    or url.scheme != 'https' or not url.hostname or url.username or url.password
                    or url.query or url.fragment or url.port not in [None, 443]):
                raise ValueError('Invalid permanent mirrored asset receipt')
            seen_hashes.add(asset['sha256'])
            approved_images.add(asset['url'])
    total, seen = 0, set()
    for bank in banks:
        for field in ['name', 'subjectName', 'categoryName']:
            if not 1 <= len(text(bank[field]).strip()) <= 128:
                raise ValueError('Invalid bank or category name')
        if bank['name'] in seen:
            raise ValueError('Duplicate bank name')
        seen.add(bank['name'])
        if bank.get('warnings') or bank.get('conflicts'):
            raise ValueError('Unresolved source conflicts')
        qs = bank['questions']
        if not qs or [q['number'] for q in qs] != list(range(1, len(qs)+1)):
            raise ValueError('Question numbers must be complete, unique and ordered')
        for q in qs:
            if q['type'] not in ['single', 'multi', 'judge', 'blank', 'open']:
                raise ValueError('Unknown question type')
            if not isinstance(q['options'], list):
                raise ValueError('Options must be a list')
            if not q['title'].strip() or not q['answer'].strip():
                raise ValueError('Empty question or reference answer')
            if q['type'] == 'single':
                if not 2 <= len(q['options']) <= 8 or q['answer'] not in 'ABCDEFGH'[:len(q['options'])] or len(q['answer']) != 1:
                    raise ValueError('Invalid single-choice answer')
            if q['type'] == 'judge' and (q['answer'] not in ['true', 'false'] or q['options'] not in [['True', 'False'], ['正确', '错误']]):
                raise ValueError('Judgment options must have true before false')
            for value in values(q):
                text(value)
                if '```mermaid' in value:
                    raise ValueError('Unrendered diagram')
                for match in re.finditer(r'!\[[^\]]*\]\(([^\s)]+)', value):
                    approved = match[1] in approved_images if 'assets' in bundle else match[1].startswith('https://bigo.codeflux.top/exam-assets/')
                    if not approved:
                        raise ValueError('Unmirrored question image')
            total += 1
    if bundle.get('expectedQuestionCount') != total:
        raise ValueError('Unexpected total question count')
    return total


def guard(condition, message):
    return f"IF {condition} THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT={quote(message)}; END IF;"


def digest_sql(bank_var='bid'):
    fields = ','.join(f"COALESCE(CAST({field} AS CHAR),'')" for field in FIELDS)
    return f"(SELECT SHA2(GROUP_CONCAT(SHA2(CONCAT_WS(CHAR(31),{fields}),256) ORDER BY sort_no,id SEPARATOR ''),256) FROM question_item WHERE bank_id={bank_var} AND deleted_at IS NULL)"


def verify_bank(bank, owner, marker):
    lines = [f"SELECT id INTO bid FROM question_bank WHERE owner_user_id={owner} AND name={quote(bank['name'])} AND deleted_at IS NULL;"]
    metadata = (f"SELECT COUNT(*) FROM question_bank b JOIN course_subject s ON s.id=b.subject_id "
                f"JOIN course_category c ON c.id=b.category_id WHERE b.id=bid AND b.description={quote(marker)} "
                f"AND b.total_count={len(bank['questions'])} AND b.is_public=0 AND b.status='DRAFT' "
                f"AND s.owner_user_id={owner} AND s.name={quote(bank['subjectName'])} AND s.deleted_at IS NULL "
                f"AND c.owner_user_id={owner} AND c.subject_id=s.id AND c.name={quote(bank['categoryName'])} AND c.deleted_at IS NULL")
    lines += [guard(f"({metadata})<>1", 'Bank metadata differs'),
              guard(f"(SELECT COUNT(*) FROM question_item WHERE bank_id=bid AND deleted_at IS NULL)<>{len(bank['questions'])}", 'Question count differs'),
              guard(f"NOT ({digest_sql()} <=> {quote(bank_digest(bank))})", 'Question content differs')]
    return lines


def generate(bundle, mode='plan', apply=False):
    total = validate(bundle)
    if mode == 'plan':
        return generate_stream_plan(bundle, apply)
    owner, marker = bundle['ownerUserId'], bundle['marker']
    banks = bundle['banks']
    suffix = hashlib.sha256(marker.encode()).hexdigest()[:16]
    proc, lock = f'bigo_exam_{suffix}', f'bigo.exam.{suffix}'
    lines = ["SET NAMES utf8mb4;", "SET SESSION sql_mode=CONCAT_WS(',',@@SESSION.sql_mode,'NO_BACKSLASH_ESCAPES');",
             'SET SESSION group_concat_max_len=16777216;', 'SET SESSION innodb_lock_wait_timeout=10;',
             f'DROP PROCEDURE IF EXISTS {proc};', 'DELIMITER $$', f'CREATE PROCEDURE {proc}()', 'body: BEGIN',
             'DECLARE bid BIGINT DEFAULT 0;', 'DECLARE sid BIGINT DEFAULT 0;', 'DECLARE cid BIGINT DEFAULT 0;',
             'DECLARE existing_count INT DEFAULT 0;',
             f"DECLARE EXIT HANDLER FOR SQLEXCEPTION BEGIN ROLLBACK; DO RELEASE_LOCK({quote(lock)}); RESIGNAL; END;",
             guard(f"COALESCE(GET_LOCK({quote(lock)},10),0)<>1", 'Import already running'), 'START TRANSACTION;',
             guard(f"(SELECT COUNT(*) FROM user_account WHERE id={owner} AND deleted_at IS NULL)<>1", 'Owner not found'),
             f"SELECT COUNT(*) INTO existing_count FROM question_bank WHERE owner_user_id={owner} AND description={quote(marker)};"]

    def emit_verify():
        for b in banks:
            lines.append(guard(f"(SELECT COUNT(*) FROM question_bank WHERE owner_user_id={owner} AND name={quote(b['name'])} AND deleted_at IS NULL)<>1", 'Imported bank missing or ambiguous'))
            lines.extend(verify_bank(b, owner, marker))

    if mode in ['verify', 'rollback']:
        lines.append(guard(f'existing_count<>{len(banks)}', 'Import manifest differs'))
        emit_verify()
        if mode == 'rollback':
            # Refuse to erase user activity added after import, even if it is
            # soft-deleted. A routine rollback never rewrites user history.
            for table, field in [('user_question_progress', 'bank_id'), ('user_question_answer_record', 'bank_id'),
                                 ('user_wrong_question_bookmark', 'bank_id'), ('question_note', 'bank_id'),
                                 ('wrong_book_item', 'bank_id'), ('paper_exam', 'bank_id'), ('paper_grade', 'bank_id'),
                                 ('daily_question_assignment', 'bank_id'), ('ai_chat_session', 'context_bank_id')]:
                lines.append(guard(f"EXISTS(SELECT 1 FROM {table} x JOIN question_bank b ON b.id=x.{field} WHERE b.owner_user_id={owner} AND b.description={quote(marker)})", 'User activity exists; rollback stopped'))
            for table in ['question_bank_tag', 'question_item']:
                lines.append(f"DELETE x FROM {table} x JOIN question_bank b ON b.id=x.bank_id WHERE b.owner_user_id={owner} AND b.description={quote(marker)};")
            lines += [f"DELETE FROM question_bank WHERE owner_user_id={owner} AND description={quote(marker)};",
                      f"DELETE c FROM course_category c LEFT JOIN question_bank b ON b.category_id=c.id WHERE c.owner_user_id={owner} AND c.description={quote(marker)} AND b.id IS NULL;",
                      f"DELETE s FROM course_subject s LEFT JOIN course_category c ON c.subject_id=s.id LEFT JOIN question_bank b ON b.subject_id=s.id WHERE s.owner_user_id={owner} AND s.description={quote(marker)} AND c.id IS NULL AND b.id IS NULL;",
                      "SELECT 'ROLLBACK_RESTORED' AS result;"]
            lines.append('COMMIT;' if apply else 'ROLLBACK;')
        else:
            lines += [f"SELECT 'VERIFIED' AS result,{len(banks)} AS banks,{total} AS questions;", 'ROLLBACK;']
    lines += [f'DO RELEASE_LOCK({quote(lock)});', 'END$$', 'DELIMITER ;', f'CALL {proc}();', f'DROP PROCEDURE {proc};']
    return '\n'.join(lines) + '\n'


def generate_stream_plan(bundle, apply):
    """Keep question text outside stored routines to bound parser memory.

    Creating an entire multi-megabyte dataset as one stored routine retains its
    literal/AST allocations on small MySQL instances. Here only small guards
    are routines; each question is an independent wire statement in the SAME
    transaction. A client error without --force closes and rolls back it.
    """
    banks, owner, marker = bundle['banks'], bundle['ownerUserId'], bundle['marker']
    total = bundle['expectedQuestionCount']
    suffix = hashlib.sha256(marker.encode()).hexdigest()[:16]
    pre, finish, lock = f'bigo_exam_{suffix}_pre', f'bigo_exam_{suffix}_finish', f'bigo.exam.{suffix}'
    lines = ["SET NAMES utf8mb4;", "SET SESSION sql_mode=CONCAT_WS(',',@@SESSION.sql_mode,'NO_BACKSLASH_ESCAPES');",
             'SET SESSION group_concat_max_len=1048576;', 'SET SESSION innodb_lock_wait_timeout=10;',
             f'DROP PROCEDURE IF EXISTS {pre};', f'DROP PROCEDURE IF EXISTS {finish};', 'DELIMITER $$']
    handler = f"DECLARE EXIT HANDLER FOR SQLEXCEPTION BEGIN ROLLBACK; DO RELEASE_LOCK({quote(lock)}); RESIGNAL; END;"
    lines += [f'CREATE PROCEDURE {pre}()', 'BEGIN', 'DECLARE bid BIGINT DEFAULT 0;',
              'DECLARE existing_count INT DEFAULT 0;', handler,
              guard(f"COALESCE(GET_LOCK({quote(lock)},10),0)<>1", 'Import already running'),
              'START TRANSACTION;',
              guard(f"(SELECT COUNT(*) FROM user_account WHERE id={owner} AND deleted_at IS NULL)<>1", 'Owner not found'),
              f"SELECT COUNT(*) INTO existing_count FROM question_bank WHERE owner_user_id={owner} AND description={quote(marker)};",
              'SET @bigo_exam_apply=1;', f'IF existing_count={len(banks)} THEN']
    for bank in banks:
        lines.append(guard(f"(SELECT COUNT(*) FROM question_bank WHERE owner_user_id={owner} AND name={quote(bank['name'])} AND deleted_at IS NULL)<>1", 'Imported bank missing or ambiguous'))
        lines.extend(verify_bank(bank, owner, marker))
    lines += ['SET @bigo_exam_apply=0;', 'ELSE', guard('existing_count<>0', 'Partial prior import; stopped')]
    for bank in banks:
        lines.append(guard(f"EXISTS(SELECT 1 FROM question_bank WHERE owner_user_id={owner} AND name={quote(bank['name'])})", 'Bank name collision; stopped'))
    lines += ['END IF;', 'END$$', f'CREATE PROCEDURE {finish}()', 'BEGIN', 'DECLARE bid BIGINT DEFAULT 0;', handler,
              guard(f"NOT (IS_USED_LOCK({quote(lock)}) <=> CONNECTION_ID())", 'Import session lost its lock'),
              guard('COALESCE(@bigo_exam_apply,-1) NOT IN (0,1)', 'Import not initialized')]
    for bank in banks:
        lines.append(guard(f"(SELECT COUNT(*) FROM question_bank WHERE owner_user_id={owner} AND name={quote(bank['name'])} AND deleted_at IS NULL)<>1", 'Imported bank missing or ambiguous'))
        lines.extend(verify_bank(bank, owner, marker))
    lines += ['IF @bigo_exam_apply=0 THEN', 'ROLLBACK;',
              f"SELECT 'SKIPPED_UNCHANGED' AS result,{len(banks)} AS banks,{total} AS questions;", 'ELSE',
              'COMMIT;' if apply else 'ROLLBACK;',
              f"SELECT {quote('APPLIED' if apply else 'DRY_RUN_OK')} AS result,{len(banks)} AS banks,{total} AS questions;",
              'END IF;', f'DO RELEASE_LOCK({quote(lock)});', 'END$$', 'DELIMITER ;', f'CALL {pre}();']
    subjects = {}
    for bank in banks:
        subjects.setdefault(bank['subjectName'], set()).add(bank['categoryName'])
    for subject, categories in subjects.items():
        sq = quote(subject)
        lines += [f"INSERT INTO course_subject(owner_user_id,name,description,created_at,updated_at) SELECT {owner},{sq},{quote(marker)},NOW(3),NOW(3) WHERE @bigo_exam_apply=1 AND NOT EXISTS(SELECT 1 FROM course_subject WHERE owner_user_id={owner} AND name={sq} AND deleted_at IS NULL);",
                  f"SET @bigo_sid=(SELECT id FROM course_subject WHERE owner_user_id={owner} AND name={sq} AND deleted_at IS NULL);"]
        for category in sorted(categories):
            cq = quote(category)
            lines += [f"INSERT INTO course_category(owner_user_id,subject_id,name,description,created_at,updated_at) SELECT {owner},@bigo_sid,{cq},{quote(marker)},NOW(3),NOW(3) WHERE @bigo_exam_apply=1 AND NOT EXISTS(SELECT 1 FROM course_category WHERE owner_user_id={owner} AND subject_id=@bigo_sid AND name={cq} AND deleted_at IS NULL);",
                      f"SET @bigo_cid=(SELECT id FROM course_category WHERE owner_user_id={owner} AND subject_id=@bigo_sid AND name={cq} AND deleted_at IS NULL);"]
            for bank in (b for b in banks if b['subjectName'] == subject and b['categoryName'] == category):
                lines += [f"INSERT INTO question_bank(owner_user_id,name,subject_id,category_id,description,total_count,status,is_public,created_at,updated_at) SELECT {owner},{quote(bank['name'])},@bigo_sid,@bigo_cid,{quote(marker)},{len(bank['questions'])},'DRAFT',0,NOW(3),NOW(3) WHERE @bigo_exam_apply=1;",
                          f"SET @bigo_bid=(SELECT id FROM question_bank WHERE owner_user_id={owner} AND name={quote(bank['name'])} AND deleted_at IS NULL);",
                          "INSERT INTO question_bank_tag(bank_id,tag_name,created_at,updated_at) SELECT @bigo_bid,'历年真题',NOW(3),NOW(3) WHERE @bigo_exam_apply=1;"]
                for q in bank['questions']:
                    vs = ','.join(quote(v) for v in values(q))
                    lines.append(f"INSERT INTO question_item(bank_id,{','.join(FIELDS)},sub_questions_json,created_at,updated_at) SELECT @bigo_bid,{vs},'[]',NOW(3),NOW(3) WHERE @bigo_exam_apply=1;")
    lines += [f'CALL {finish}();', f'DROP PROCEDURE {pre};', f'DROP PROCEDURE {finish};']
    return '\n'.join(lines) + '\n'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('input', type=Path)
    parser.add_argument('--mode', choices=['validate', 'plan', 'verify', 'rollback'], default='validate')
    parser.add_argument('--output', type=Path)
    parser.add_argument('--apply', action='store_true', help='Commit generated plan/rollback SQL instead of rolling back')
    args = parser.parse_args()
    bundle = json.loads(args.input.read_text(encoding='utf-8'))
    total = validate(bundle)
    if args.mode == 'validate':
        print(f"VALIDATED banks={len(bundle['banks'])} questions={total}")
    else:
        if not args.output:
            parser.error('--output is required for SQL generation')
        args.output.write_text(generate(bundle, args.mode, args.apply), encoding='utf-8')
        print(f"SQL_READY mode={args.mode} commit={str(args.apply).lower()} banks={len(bundle['banks'])} questions={total}")


if __name__ == '__main__':
    main()
