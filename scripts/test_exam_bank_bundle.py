import copy
import unittest

from exam_bank_bundle import bank_digest, generate, validate


def fixture():
    return {
        'version': 1, 'marker': 'test-exams-20261221', 'ownerUserId': 3,
        'expectedBankCount': 1, 'expectedQuestionCount': 2,
        'banks': [{'name': "2026年测试 O'Brien", 'subjectName': '测试科目', 'categoryName': '年度题',
                   'questions': [
                       {'number': 1, 'type': 'single', 'title': r'计算 $\sqrt{x}$',
                        'chapter': '选择题', 'options': ['甲', '乙'], 'answer': 'A', 'analysis': ''},
                       {'number': 2, 'type': 'judge', 'title': '判断下列陈述', 'chapter': '判断题',
                        'options': ['True', 'False'], 'answer': 'false', 'analysis': ''},
                   ]}],
    }


class ExamBundleTests(unittest.TestCase):
    def test_validation_requires_complete_counts_and_numbers(self):
        self.assertEqual(validate(fixture()), 2)
        for mutate in [lambda x: x.update(expectedQuestionCount=3),
                       lambda x: x['banks'][0]['questions'][1].update(number=3),
                       lambda x: x['banks'][0]['questions'][0].update(answer='C'),
                       lambda x: x['banks'][0]['questions'][0].update(title=''),
                       lambda x: x['banks'][0].update(conflicts=['unresolved'])]:
            data = fixture()
            mutate(data)
            with self.assertRaises(ValueError):
                validate(data)

    def test_rendering_and_judgment_gates(self):
        for mutate in [lambda x: x['banks'][0]['questions'][0].update(title='```mermaid\ngraph TD\nA-->B\n```'),
                       lambda x: x['banks'][0]['questions'][0].update(title='![题图](https://example.com/lost.png)'),
                       lambda x: x['banks'][0]['questions'][1].update(options=['False', 'True'])]:
            data = fixture()
            mutate(data)
            with self.assertRaises(ValueError):
                validate(data)

    def test_mirrored_asset_manifest_is_exact_and_permanent(self):
        data = fixture()
        data['assets'] = [{'sha256': 'a' * 64, 'url': 'https://example.oss.example.org/question.png'}]
        data['banks'][0]['questions'][0]['title'] += '\n![题图](https://example.oss.example.org/question.png)'
        self.assertEqual(validate(data), 2)
        invalid = copy.deepcopy(data)
        invalid['assets'][0]['url'] += '?temporary-token=example'
        with self.assertRaises(ValueError):
            validate(invalid)
        invalid = copy.deepcopy(data)
        invalid['assets'][0]['url'] = 'https://example.oss.example.org/other.png'
        with self.assertRaises(ValueError):
            validate(invalid)

    def test_plan_rolls_back_by_default_and_preserves_latex(self):
        sql = generate(fixture())
        self.assertIn('NO_BACKSLASH_ESCAPES', sql)
        self.assertIn(r'$\sqrt{x}$', sql)
        self.assertIn("O''Brien", sql)
        self.assertIn("'DRY_RUN_OK'", sql)
        self.assertNotIn('COMMIT;', sql)
        self.assertIn('START TRANSACTION;', sql)

    def test_apply_is_explicit_idempotent_and_owner_isolated(self):
        sql = generate(fixture(), apply=True)
        self.assertIn('COMMIT;', sql)
        self.assertIn('SKIPPED_UNCHANGED', sql)
        self.assertIn('Bank name collision; stopped', sql)
        self.assertIn('owner_user_id=3', sql)
        self.assertNotIn('UPDATE question_item', sql)

    def test_large_question_text_is_streamed_outside_routines(self):
        data = fixture()
        data['banks'][0]['questions'][0]['analysis'] = 'UNIQUE_LONG_QUESTION_TEXT' * 10000
        sql = generate(data, apply=True)
        routines, writes = sql.split('DELIMITER ;', 1)
        self.assertNotIn('UNIQUE_LONG_QUESTION_TEXT', routines)
        self.assertIn('UNIQUE_LONG_QUESTION_TEXT', writes)
        self.assertNotIn('START TRANSACTION;', writes)
        self.assertIn('WHERE @bigo_exam_apply=1', writes)

    def test_digest_changes_for_answer_or_option_changes(self):
        bank = fixture()['banks'][0]
        altered = copy.deepcopy(bank)
        altered['questions'][0]['answer'] = 'B'
        self.assertNotEqual(bank_digest(bank), bank_digest(altered))
        altered = copy.deepcopy(bank)
        altered['questions'][0]['options'].reverse()
        self.assertNotEqual(bank_digest(bank), bank_digest(altered))

    def test_rollback_refuses_user_activity_and_only_targets_manifest(self):
        sql = generate(fixture(), 'rollback', apply=True)
        self.assertIn('Question content differs', sql)
        for table in ['user_question_answer_record', 'paper_exam', 'wrong_book_item',
                      'daily_question_assignment', 'ai_chat_session']:
            self.assertIn('FROM ' + table + ' x JOIN question_bank', sql)
        self.assertIn("b.owner_user_id=3 AND b.description='test-exams-20261221'", sql)
        self.assertIn('ROLLBACK_RESTORED', sql)
        self.assertNotIn('DELETE FROM user_question_answer_record', sql)


if __name__ == '__main__':
    unittest.main()
