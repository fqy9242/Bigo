type WrongBookReference = Pick<Api.Bigo.WrongBook, 'id' | 'name'>

export interface WrongBookPaperOption extends Api.Bigo.PaperExam {
  wrongBookId: number
  wrongBookName: string
}

export async function loadWrongBookPaperOptions(
  books: WrongBookReference[],
  fetchPapers: (bookId: number) => Promise<Api.Bigo.PaperExam[]>
): Promise<WrongBookPaperOption[]> {
  const groups = await Promise.all(
    books.map(async (book) =>
      (await fetchPapers(book.id)).map((paper) => ({
        ...paper,
        wrongBookId: book.id,
        wrongBookName: book.name
      }))
    )
  )
  return groups
    .flat()
    .sort(
      (left, right) =>
        right.createdAt.localeCompare(left.createdAt) || Number(right.id) - Number(left.id)
    )
}

export function selectInitialWrongBookPaperId(
  papers: WrongBookPaperOption[],
  preferredPaperId?: number
): number | undefined {
  if (papers.some((paper) => paper.id === preferredPaperId)) return preferredPaperId
  return papers[0]?.id
}
