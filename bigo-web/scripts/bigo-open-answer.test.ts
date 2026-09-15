import assert from 'node:assert/strict'
import { getMarkdownEditorValue } from '../src/utils/bigo/markdown-editor'
import { renderQuestionMarkdown } from '../src/utils/bigo/markdown'
import { createLatestRequestGuard } from '../src/utils/bigo/latest-request'
import { normalizeWrongBookItem } from '../src/utils/bigo/wrong-book'
import { buildPaperDownloadFilename } from '../src/utils/bigo/wrong-book'
import {
  loadWrongBookPaperOptions,
  selectInitialWrongBookPaperId
} from '../src/utils/bigo/wrong-book-paper'
import { findPaperByBarcode, normalizePaperBarcodeValue } from '../src/utils/bigo/paper-barcode'
import {
  buildOpenUserAnswer,
  getOpenAnswerSlots,
  isChoiceQuestionType,
  isOpenQuestionType
} from '../src/utils/bigo/practice-answer'

assert.equal(getMarkdownEditorValue(undefined), '')
assert.equal(getMarkdownEditorValue(null), '')
assert.equal(getMarkdownEditorValue('已经作答'), '已经作答')

assert.equal(
  renderQuestionMarkdown('### 解题思路\n\n- **关键点**\n- `O(n)`'),
  '<h3>解题思路</h3>\n<ul><li><strong>关键点</strong></li><li><code>O(n)</code></li></ul>'
)

const latestItemsRequest = createLatestRequestGuard()
const firstItemsRequest = latestItemsRequest.begin()
const secondItemsRequest = latestItemsRequest.begin()
assert.equal(latestItemsRequest.isLatest(firstItemsRequest), false)
assert.equal(latestItemsRequest.isLatest(secondItemsRequest), true)

const normalizedWrongBookItem = normalizeWrongBookItem({ options: null, imageUrls: null })
assert.deepEqual(normalizedWrongBookItem.options, [])
assert.deepEqual(normalizedWrongBookItem.imageUrls, [])

const requestedWrongBookPaperIds: number[] = []
const wrongBookPaperOptions = await loadWrongBookPaperOptions(
  [
    { id: 1, name: '默认错题本' },
    { id: 2, name: '定期复盘' }
  ],
  async (bookId) => {
    requestedWrongBookPaperIds.push(bookId)
    return bookId === 1
      ? [
          {
            id: 12,
            paperCode: 'BGOLD',
            title: '默认错题本复习卷',
            questionCount: 46,
            totalScore: 100,
            hasConfiguredScores: false,
            createdAt: '2026-09-14 15:09:36'
          }
        ]
      : [
          {
            id: 18,
            paperCode: 'BGAUTO',
            title: '定期复盘错题复习卷',
            questionCount: 5,
            totalScore: 100,
            hasConfiguredScores: false,
            createdAt: '2026-09-15 06:30:17'
          }
        ]
  }
)
assert.deepEqual(requestedWrongBookPaperIds, [1, 2])
assert.deepEqual(
  wrongBookPaperOptions.map((paper) => [paper.id, paper.wrongBookName]),
  [
    [18, '定期复盘'],
    [12, '默认错题本']
  ]
)
assert.equal(selectInitialWrongBookPaperId(wrongBookPaperOptions), 18)
assert.equal(selectInitialWrongBookPaperId(wrongBookPaperOptions, 12), 12)
assert.equal(normalizePaperBarcodeValue(' bg0123456789abcdef '), 'BG0123456789ABCDEF')
assert.equal(normalizePaperBarcodeValue('BGINVALID'), undefined)
assert.equal(
  findPaperByBarcode(
    [
      { id: 18, paperCode: 'BGB1213127CF7C9B3E' },
      { id: 12, paperCode: 'BG9828E6ED4F219C0B' }
    ],
    'bgb1213127cf7c9b3e'
  )?.id,
  18
)

const nestedCasesMarkdown = String.raw`(2) 求方程 $\begin{cases}2yy''=y'^2+y^2, \\ y(0)=1,y'(0)=-1\end{cases}$ 的特解。`
const nestedCasesHTML = renderQuestionMarkdown(nestedCasesMarkdown)
const nestedCasesVisibleText = nestedCasesHTML.replace(/<[^>]+>/g, '')
assert.doesNotMatch(nestedCasesVisibleText, /BIGOMATH/)
assert.match(nestedCasesHTML, /class="mtable"/)

assert.equal(
  buildPaperDownloadFilename(
    '定期复盘-错题复习',
    'BG5E2EB2B4C611017B',
    new Date(2026, 8, 14, 20, 47, 1)
  ),
  '定期复盘-错题复习-20260914-204701-BG5E2EB2B4C611017B.pdf'
)

assert.equal(
  renderQuestionMarkdown(
    '![哈夫曼树](https://example.com/huffman.png)\n\n| 顶点 | 次数 |\n| --- | ---: |\n| 0 | 3 |'
  ),
  '<p><img src="https://example.com/huffman.png" alt="哈夫曼树" loading="lazy"></p>\n<table><thead><tr><th>顶点</th><th>次数</th></tr></thead><tbody><tr><td>0</td><td>3</td></tr></tbody></table>'
)

const renderedEscapedMath = renderQuestionMarkdown(
  String.raw`求方程 \$(x+1)y'' + y' = \ln(x+1)\$ 的通解`
)
assert.match(renderedEscapedMath, /class="katex"/)

const renderedCases = renderQuestionMarkdown(
  String.raw`\[\begin{cases}2yy''=y'^2+y^2\\y(0)=1\end{cases}\]`
)
assert.match(renderedCases, /class="katex-display"/)

const renderedBareCases = renderQuestionMarkdown(
  String.raw`求解 \begin{cases}x+y=2\\x-y=0\end{cases} 的解。`
)
assert.match(renderedBareCases, /class="katex-display"/)
assert.doesNotMatch(renderedBareCases, /\\begin\{cases\}/)

assert.equal(isOpenQuestionType('问答题'), true)
assert.equal(isChoiceQuestionType('问答题'), false)

assert.deepEqual(getOpenAnswerSlots({ type: '问答题' }), [
  {
    key: 'main',
    label: '整题作答',
    isSubQuestion: false
  }
])

assert.deepEqual(
  getOpenAnswerSlots({
    questionType: 'open',
    subQuestions: [
      { id: 'q1', title: '第一问' },
      { id: '', title: '第二问' }
    ]
  }),
  [
    {
      key: 'q1',
      label: '问题 1 作答',
      isSubQuestion: true
    },
    {
      key: 'sub-2',
      label: '问题 2 作答',
      isSubQuestion: true
    }
  ]
)

assert.equal(
  buildOpenUserAnswer(
    [
      { key: 'q1', label: '小问 1 作答', isSubQuestion: true },
      { key: 'q2', label: '小问 2 作答', isSubQuestion: true }
    ],
    {
      q1: '第一问答案',
      q2: '第二问答案'
    }
  ),
  '### 小问 1\n第一问答案\n\n### 小问 2\n第二问答案'
)
