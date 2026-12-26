interface Question {
  title: string
  detail: string
  action: string
  answer: (yes: boolean) => void
}

/** Asks before something that removes a record. Resolves to true when the person goes ahead. */
export function useConfirm() {
  const question = useState<Question | null>('question', () => null)

  function confirm(title: string, detail: string, action: string): Promise<boolean> {
    return new Promise((resolve) => {
      question.value = {
        title,
        detail,
        action,
        answer: (yes) => {
          question.value = null
          resolve(yes)
        },
      }
    })
  }
  return { question, confirm }
}
