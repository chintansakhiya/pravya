/** One short message at the bottom of the screen, such as "Work saved" */
export function useNotice() {
  const notice = useState<{ text: string, bad: boolean, id: number } | null>('notice', () => null)

  function notify(text: string, bad = false) {
    const id = (notice.value?.id ?? 0) + 1
    notice.value = { text, bad, id }
    setTimeout(() => {
      if (notice.value?.id === id) notice.value = null
    }, bad ? 7000 : 3500)
  }
  return { notice, notify }
}
